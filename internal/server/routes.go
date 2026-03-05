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
	provision := middlewares.Provision(s.Queries)
	authChain := func(h http.HandlerFunc) http.Handler {
		return Chain(h, auth, provision)
	}

	// Health (public)
	s.mux.HandleFunc("GET /health", handlers.Health)

	// Profiles (public)
	s.mux.HandleFunc("GET /users/{username}", profiles.GetByUsername)
	s.mux.HandleFunc("GET /users/{username}/commits", profiles.GetUserCommits)

	// Me (authenticated)
	s.mux.Handle("GET /me", authChain(profiles.GetMe))

	// Commits (public reads)
	s.mux.HandleFunc("GET /commits", commits.List)
	s.mux.HandleFunc("GET /commits/{commit_id}", commits.Get)

	// Commits (authenticated writes)
	s.mux.Handle("POST /commits", authChain(commits.Create))
	s.mux.Handle("PATCH /commits/{commit_id}", authChain(commits.Update))
	s.mux.Handle("DELETE /commits/{commit_id}", authChain(commits.Delete))
	s.mux.Handle("POST /commits/{commit_id}/activate", authChain(commits.Activate))
	s.mux.Handle("POST /commits/{commit_id}/resolve", authChain(commits.Resolve))

	// Amendments (public read, authenticated write)
	s.mux.HandleFunc("GET /commits/{commit_id}/amendments", amendments.List)
	s.mux.Handle("POST /commits/{commit_id}/amendments", authChain(amendments.Create))

	// Reflections (public read, authenticated write)
	s.mux.HandleFunc("GET /commits/{commit_id}/reflection", reflections.Get)
	s.mux.Handle("PATCH /commits/{commit_id}/reflection", authChain(reflections.Update))
}
