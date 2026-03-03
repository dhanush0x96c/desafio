package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/dhanush0x96c/desafio/internal/middlewares"
	"github.com/dhanush0x96c/desafio/internal/server"
)

func main() {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	srv := server.New(
		middlewares.Logging,
	)

	slog.Info("starting server", "addr", addr)
	if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
		slog.Error("server exited", "error", err)
		os.Exit(1)
	}
}
