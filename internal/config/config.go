package config

import (
	"fmt"
	"net/url"

	"github.com/baubbletump/transfer-core/utils"
)

type Config struct {
	HTTPAddr    string
	DatabaseURL string
}

func Load() *Config {
	return &Config{
		HTTPAddr:    utils.Getenv("SERVER_PORT", ":8080"),
		DatabaseURL: getDBConnStr(),
	}
}

func getDBConnStr() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		url.QueryEscape(utils.Getenv("DB_USER", "postgres")),
		url.QueryEscape(utils.Getenv("DB_PASSWORD", "postgres")),
		utils.Getenv("DB_HOST", "localhost"),
		utils.Getenv("DB_PORT", "5432"),
		utils.Getenv("DB_NAME", "transfer"),
		utils.Getenv("DB_SSL", "disable"),
	)
}
