package core_logger

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Структура-обертка над *zap.Logger, в которой
// помимо указателя на логгер есть указать на файл,
// в который пишим логи
type Logger struct {
	*zap.Logger

	file *os.File
}

// Специальный ключ для сохранения логгера в контексте обработчиков
type loggerContextKey struct{}

var (
	key = loggerContextKey{}
)

// NewLogger -- создает новый логгер, который пишет в stdout и в файл
// Каждый запуск создает новый лог-файл в формате "2006-01-02T15-04-05.000000.log"
//
// zapcore.Tee запись одновременно в несколько "ядер"
// запись в одно ядро -- автоматически запись в другое
func NewLogger(config Config) (*Logger, error) {
	zapLvl := zap.NewAtomicLevel()
	if err := zapLvl.UnmarshalText([]byte(config.Level)); err != nil {
		return nil, fmt.Errorf("unmarshal logger level from config: %w", err)
	}

	if err := os.MkdirAll(config.Folder, 0755); err != nil {
		return nil, fmt.Errorf("make logger dir by config value: %w", err)
	}

	timeStamp := time.Now().UTC().Format("2006-01-02T15-04-05.000000")

	logFilePath := filepath.Join(config.Folder, fmt.Sprintf("%s.log", timeStamp))

	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY, 0644)

	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}

	zapConfig := zap.NewDevelopmentEncoderConfig()
	zapConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02T15-04-05.000000")

	zapEncoder := zapcore.NewConsoleEncoder(zapConfig)

	// Пишем логи одновременно в stdout и в file
	core := zapcore.NewTee(
		zapcore.NewCore(zapEncoder, zapcore.AddSync(os.Stdout), zapLvl),
		zapcore.NewCore(zapEncoder, zapcore.AddSync(logFile), zapLvl),
	)

	// Добавляет к каждому сообщению имя файла и строку
	zapLogger := zap.New(core, zap.AddCaller())

	return &Logger{
		Logger: zapLogger,
		file:   logFile,
	}, nil
}

// Передает логгер в контекст. Используется в middleware Logger
// Поэтому все последующие обработчики могут получить логгер из контекста
func ToContext(ctx context.Context, log *Logger) context.Context {
	return context.WithValue(ctx, key, log)
}

// Получение логгера из контекста
// Если логгер не был получен, то это системная ошибка -- паника
// Означает что Middleware Logger не был подключен
func FromContext(ctx context.Context) *Logger {
	logger, ok := ctx.Value(key).(*Logger)
	if !ok {
		panic("no logger in cotext")
	}

	return logger
}

// Создает новый логгер, с дополнительынми полями
func (l *Logger) With(fields ...zap.Field) *Logger {
	return &Logger{
		Logger: l.Logger.With(fields...),
		file:   l.file,
	}
}

// Закритие лог-файла при завершинии работы программы
// обязательно через defer в main.go
func (l *Logger) Close() {
	if err := l.file.Close(); err != nil {
		fmt.Println("failed to close logger file: ", err)
	}
}
