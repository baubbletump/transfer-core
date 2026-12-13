package main

import (
	"context"
	"embed"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/baubbletump/transfer-core/internal/migrator"
	"github.com/baubbletump/transfer-core/internal/server"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	pool, err := pgxpool.New(ctx, server.GetDBConnStr())
	if err != nil {
		log.Fatalf("connect to database: %v", err)
		return
	}
	defer pool.Close()
	m := migrator.New(pool, migrationsFS, "migrations")
	if err := m.Run(ctx); err != nil {
		log.Fatalf("migrator: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	http.ListenAndServe(":8080", nil)
}
