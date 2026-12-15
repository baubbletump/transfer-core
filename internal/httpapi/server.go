package httpapi

import (
	"net/http"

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

	return mux
}
