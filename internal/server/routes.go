package server

import (
	"github.com/dhanush0x96c/desafio/internal/handlers"
)

func (s *Server) routes() {
	s.mux.HandleFunc("GET /health", handlers.Health)
}
