package core_config

import (
	"fmt"
	"os"
	"time"
)

// Config хранит общие настройки приложения
type Config struct {
	// TimeZone задачет часовой пояст для time.Local во всем приложении
	// Все time.Now() будут возвращать время в этом часовом поясе
	TimeZone *time.Location
}

// NewConfig читает временную зону из файла конфигурации
// Переменная TIME_ZONE указывается как IANA-идентификатор часового пояса:
// - UTC
// - Europe/Moscow и т.д.
func NewConfig() (*Config, error) {
	timeZone := os.Getenv("TIME_ZONE")
	if timeZone == "" {
		timeZone = "UTC"
	}

	zone, err := time.LoadLocation(timeZone)

	if err != nil {
		return nil, fmt.Errorf("load time zone: %w", zone)
	}

	return &Config{
		TimeZone: zone,
	}, nil
}

func NewMustConfig() *Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("get core config: %w", err)
		panic(err)
	}

	return config
}
