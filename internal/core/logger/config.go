package core_logger

import (
	"fmt"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

// Хранит настройки логгера, читаем из перменных окружения
// kelseyhightower/envconfig автоматически вытащит поля с префиксом LOGGER_
// из env-файла: LOGGER_LEVEL, LOGGER_FOLDER
type Config struct {
	Level  string `envconfig:"LEVEL" default:"DEBUG"`
	Folder string `envconfig:"FOLDER" required:"true"`
}

func NewConfig() (Config, error) {
	_ = godotenv.Load()

	var config Config

	if err := envconfig.Process("LOGGER", &config); err != nil {
		return Config{}, fmt.Errorf("process logger envconfig: %w", err)
	}

	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("core logger config: %w", err)
		panic(err)
	}

	return config
}
