package config

import "os"

// Config holds application configuration loaded from environment variables.
type Config struct {
	ListenAddr  string
	DatabaseURL string
	JWKSURL     string
	JWTIssuer   string
	JWTAudience string
}

// Load reads configuration from environment variables, applying defaults
// suitable for local development where values are not set.
func Load() *Config {
	return &Config{
		ListenAddr:  envOrDefault("LISTEN_ADDR", ":8080"),
		DatabaseURL: envOrDefault("DATABASE_URL", "postgres://desafio:desafio@localhost:5432/desafio?sslmode=disable"),
		JWKSURL:     envOrDefault("JWKS_URL", "http://localhost:3000/api/auth/jwks"),
		JWTIssuer:   os.Getenv("JWT_ISSUER"),
		JWTAudience: os.Getenv("JWT_AUDIENCE"),
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
