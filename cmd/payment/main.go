package main

import (
	"context"
	"fmt"
	"os/signal"
	core_config "simple-payment/internal/core/config"
	core_logger "simple-payment/internal/core/logger"
	core_http_middleware "simple-payment/internal/core/transport/http/middleware"
	core_http_server "simple-payment/internal/core/transport/http/server"
	"syscall"
	"time"

	"go.uber.org/zap"
)

func main() {
	// TODO: Вытащить данные из конфига
	config := core_config.NewMustConfig()
	time.Local = config.TimeZone

	// TODO: Создать контекст, который при получении сигналов SIGINT || SIGTERM
	// позволить обработать все согласно greceful shutdown

	ctx, cancelCtx := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancelCtx()

	// TODO: Инициализация логгера. Писать будем в stdout и в файл
	loggerConfig := core_logger.NewConfigMust()
	logger, err := core_logger.NewLogger(loggerConfig)
	if err != nil {
		fmt.Println("create new logger: ", err)
	}

	// TODO: Создать пулл соединений для PostgreSQL через библиотеку pgx
	// postgresConfig := core_pgx_pool.NewConfigMust()
	// postgresPool, err := core_pgx_pool.NewPool(ctx, postgresConfig)

	if err != nil {
		logger.Fatal("Failed to init postgres pool connection: %w", zap.Error(err))
	}

	// TODO: Ручное внедрение зависимостей DI
	// Repository -> Service -> Transport
	// Каждый из слоев будет знать только об интерфейсе нижележащего

	// TODO: Сбор http сервера с Middleware
	// ( CORS -> Request_id -> Logger -> Trace -> Panic )
	httpServerConfig := core_http_server.NewConfigMust()
	httpServer := core_http_server.NewHTTPServer(
		logger,
		httpServerConfig,
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
		core_http_middleware.Panic(),
	)

	// TODO: Регистрация роутеров

	// TODO: запуск http серверера
	if err := httpServer.Run(ctx); err != nil {
		logger.Error("Error while start HTTP server: ", zap.Error(err))
	}
}
