package middlewares

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"

	"github.com/dhanush0x96c/desafio/internal/config"
	"github.com/dhanush0x96c/desafio/internal/ctxutil"
	"github.com/dhanush0x96c/desafio/internal/respond"
)

// Auth returns a middleware that verifies JWTs using a cached JWKS key set.
// Requests without a valid token receive a 401 response.
func Auth(cfg *config.Config) func(http.Handler) http.Handler {
	cache := jwk.NewCache(context.Background())

	if err := cache.Register(cfg.JWKSURL); err != nil {
		slog.Error("failed to register JWKS URL", "url", cfg.JWKSURL, "error", err)
		panic(err)
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := extractBearer(r)
			if !ok {
				respond.Error(w, http.StatusUnauthorized, "unauthorized", "Missing or malformed Authorization header")
				return
			}

			keySet, err := cache.Get(r.Context(), cfg.JWKSURL)
			if err != nil {
				slog.Error("failed to fetch JWKS", "error", err)
				respond.Error(w, http.StatusUnauthorized, "unauthorized", "Unable to verify token")
				return
			}

			parseOpts := []jwt.ParseOption{
				jwt.WithKeySet(keySet),
				jwt.WithValidate(true),
			}
			if cfg.JWTIssuer != "" {
				parseOpts = append(parseOpts, jwt.WithIssuer(cfg.JWTIssuer))
			}
			if cfg.JWTAudience != "" {
				parseOpts = append(parseOpts, jwt.WithAudience(cfg.JWTAudience))
			}

			parsed, err := jwt.Parse([]byte(token), parseOpts...)
			if err != nil {
				slog.Warn("JWT verification failed", "error", err)
				respond.Error(w, http.StatusUnauthorized, "unauthorized", "Invalid or expired token")
				return
			}

			sub := parsed.Subject()
			userID, err := uuid.Parse(sub)
			if err != nil {
				slog.Warn("JWT sub is not a valid UUID", "sub", sub)
				respond.Error(w, http.StatusUnauthorized, "unauthorized", "Invalid token subject")
				return
			}

			ctx := ctxutil.SetUserID(r.Context(), userID)

			if email, ok := parsed.Get("email"); ok {
				if s, ok := email.(string); ok {
					ctx = ctxutil.SetUserEmail(ctx, s)
				}
			}
			if name, ok := parsed.Get("name"); ok {
				if s, ok := name.(string); ok {
					ctx = ctxutil.SetUserName(ctx, s)
				}
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func extractBearer(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	if h == "" || !strings.HasPrefix(h, "Bearer ") {
		return "", false
	}
	return strings.TrimPrefix(h, "Bearer "), true
}
