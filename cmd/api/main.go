package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dhanush0x96c/desafio/internal/config"
	"github.com/dhanush0x96c/desafio/internal/db"
	"github.com/dhanush0x96c/desafio/internal/middlewares"
	"github.com/dhanush0x96c/desafio/internal/server"
)

func main() {
	cfg := config.Load()

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		slog.Error("failed to ping database", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to database")

	queries := db.New(pool)

	srv := server.New(
		cfg,
		queries,
		middlewares.Logging,
	)

	slog.Info("starting server", "addr", cfg.ListenAddr)
	if err := http.ListenAndServe(cfg.ListenAddr, srv.Handler()); err != nil {
		slog.Error("server exited", "error", err)
		os.Exit(1)
	}
}
