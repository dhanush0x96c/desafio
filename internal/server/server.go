package server

import (
	"net/http"

	"github.com/dhanush0x96c/desafio/internal/db"
)

// Server holds the HTTP mux, middleware stack, and database queries.
type Server struct {
	mux     *http.ServeMux
	mw      []Middleware
	Queries *db.Queries
}

// New creates a Server and registers all routes.
func New(queries *db.Queries, mw ...Middleware) *Server {
	s := &Server{
		mux:     http.NewServeMux(),
		mw:      mw,
		Queries: queries,
	}
	s.routes()
	return s
}

// Handler returns the mux wrapped with the middleware chain.
func (s *Server) Handler() http.Handler {
	return Chain(s.mux, s.mw...)
}
