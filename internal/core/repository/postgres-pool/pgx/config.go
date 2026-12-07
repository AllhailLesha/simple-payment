package core_pgx_pool

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config подключения к postgresql
// Поля читаются из переменных окружения с префиксом "POSTGRES_"
// POSTGRES_HOST, POSTGRES_PORT, POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB, POSTGRES_TIMEOUT
type Config struct {
	Host     string `envconfig:"HOST" required:"true"`
	Port     string `envconfig:"PORT" default:"5432"`
	User     string `envconfig:"USER" required:"true"`
	Password string `envconfig:"PASSWORD" required:"true"`
	Database string `envconfig:"DB" required:"true"`

	Timeout time.Duration `envconfig:"TIMEOUT" default:"10s"`
}

// Создание нового конфига для подлкючения к postgresql
func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("POSTGRES_", &config); err != nil {
		return Config{}, fmt.Errorf("process postres config: %w", err)
	}

	return config, nil
}

// Создание ного конфига для подключения к postgresql Обязательно
// если не получилось -- это критическая ошибка. Кидаем панику
func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("core postgres config must: %w", err)
		panic(err)
	}

	return config
}
