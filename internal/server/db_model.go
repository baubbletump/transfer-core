package server

import (
	"fmt"
	"net/url"
	"os"
)

func GetDBConnStr() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		url.QueryEscape(getenv("DB_USER", "postgres")),
		url.QueryEscape(getenv("DB_PASSWORD", "postgres")),
		getenv("DB_HOST", "localhost"),
		getenv("DB_PORT", "5432"),
		getenv("DB_NAME", "transfer"),
		getenv("DB_SSL", "disable"),
	)
}

func getenv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}
