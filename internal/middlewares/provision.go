package middlewares

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/dhanush0x96c/desafio/internal/ctxutil"
	"github.com/dhanush0x96c/desafio/internal/db"
	"github.com/dhanush0x96c/desafio/internal/respond"
)

const maxUsernameRetries = 5

// Provision returns a middleware that ensures a desafio.profiles row exists for
// the authenticated user. It must run after Auth so that userID is in context.
func Provision(queries *db.Queries) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := ctxutil.GetUserID(r.Context())
			if !ok {
				// No authenticated user — let the handler deal with it.
				next.ServeHTTP(w, r)
				return
			}

			email, _ := ctxutil.GetUserEmail(r.Context())
			name, _ := ctxutil.GetUserName(r.Context())

			username := deriveUsername(email)

			var displayName pgtype.Text
			if name != "" {
				displayName = pgtype.Text{String: name, Valid: true}
			}

			// Try to provision; retry with suffix on username collision.
			for attempt := range maxUsernameRetries {
				candidate := username
				if attempt > 0 {
					candidate = username + "-" + randomSuffix()
				}

				err := queries.ProvisionProfile(r.Context(), db.ProvisionProfileParams{
					ID:          userID,
					Username:    candidate,
					DisplayName: displayName,
				})
				if err == nil {
					break
				}

				// If the error is a unique violation on the username constraint,
				// retry with a different suffix.
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName != "profiles_pkey" {
					slog.Debug("username collision during provisioning, retrying",
						"username", candidate, "attempt", attempt+1)
					continue
				}

				// Any other error is unexpected.
				slog.Error("failed to provision profile", "user_id", userID, "error", err)
				respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to provision profile")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// deriveUsername extracts a URL-friendly username from an email address.
// Falls back to "user-<random>" if email is empty.
func deriveUsername(email string) string {
	if email == "" {
		return "user-" + randomSuffix()
	}
	prefix, _, _ := strings.Cut(email, "@")
	// Keep only alphanumerics, hyphens, underscores.
	var b strings.Builder
	for _, ch := range prefix {
		switch {
		case ch >= 'a' && ch <= 'z', ch >= '0' && ch <= '9', ch == '-', ch == '_':
			b.WriteRune(ch)
		case ch >= 'A' && ch <= 'Z':
			b.WriteRune(ch - 'A' + 'a')
		}
	}
	if b.Len() == 0 {
		return "user-" + randomSuffix()
	}
	return b.String()
}

func randomSuffix() string {
	b := make([]byte, 4)
	rand.Read(b)
	return hex.EncodeToString(b)
}
