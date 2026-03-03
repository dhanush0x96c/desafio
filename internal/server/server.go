package server

import (
	"net/http"
)

// Server holds the HTTP mux and the middleware stack.
type Server struct {
	mux *http.ServeMux
	mw  []Middleware
}

// New creates a Server and registers all routes.
func New(mw ...Middleware) *Server {
	s := &Server{
		mux: http.NewServeMux(),
		mw:  mw,
	}
	s.routes()
	return s
}

// Handler returns the mux wrapped with the middleware chain.
func (s *Server) Handler() http.Handler {
	return Chain(s.mux, s.mw...)
}
