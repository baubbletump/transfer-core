package users

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Register(mux *http.ServeMux, pool *pgxpool.Pool) {
	repository := NewRepository(pool)
	service := NewService(repository)
	handler := NewHandler(*service)

	handler.RegisterRoutes(mux)
}
