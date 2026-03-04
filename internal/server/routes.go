package server

import (
	"net/http"

	"github.com/dhanush0x96c/desafio/internal/handlers"
	"github.com/dhanush0x96c/desafio/internal/middlewares"
)

func (s *Server) routes() {
	profiles := &handlers.Profiles{Q: s.Queries}
	commits := &handlers.Commits{Q: s.Queries}
	amendments := &handlers.Amendments{Q: s.Queries}
	reflections := &handlers.Reflections{Q: s.Queries}

	auth := middlewares.Auth(s.Config)

	// Health (public)
	s.mux.HandleFunc("GET /health", handlers.Health)

	// Profiles (public)
	s.mux.HandleFunc("GET /users/{username}", profiles.GetByUsername)
	s.mux.HandleFunc("GET /users/{username}/commits", profiles.GetUserCommits)

	// Me (authenticated)
	s.mux.Handle("GET /me", auth(http.HandlerFunc(profiles.GetMe)))

	// Commits (public reads)
	s.mux.HandleFunc("GET /commits", commits.List)
	s.mux.HandleFunc("GET /commits/{commit_id}", commits.Get)

	// Commits (authenticated writes)
	s.mux.Handle("POST /commits", auth(http.HandlerFunc(commits.Create)))
	s.mux.Handle("PATCH /commits/{commit_id}", auth(http.HandlerFunc(commits.Update)))
	s.mux.Handle("DELETE /commits/{commit_id}", auth(http.HandlerFunc(commits.Delete)))
	s.mux.Handle("POST /commits/{commit_id}/activate", auth(http.HandlerFunc(commits.Activate)))
	s.mux.Handle("POST /commits/{commit_id}/resolve", auth(http.HandlerFunc(commits.Resolve)))

	// Amendments (public read, authenticated write)
	s.mux.HandleFunc("GET /commits/{commit_id}/amendments", amendments.List)
	s.mux.Handle("POST /commits/{commit_id}/amendments", auth(http.HandlerFunc(amendments.Create)))

	// Reflections (public read, authenticated write)
	s.mux.HandleFunc("GET /commits/{commit_id}/reflection", reflections.Get)
	s.mux.Handle("PATCH /commits/{commit_id}/reflection", auth(http.HandlerFunc(reflections.Update)))
}
