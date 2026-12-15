package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/baubbletump/transfer-core/internal/users"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	pool *pgxpool.Pool
}

func NewHTTPServer(pool *pgxpool.Pool) *Server {
	return &Server{
		pool: pool,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	users.Register(mux, s.pool)

	return mux
}
