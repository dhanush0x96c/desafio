package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/dhanush0x96c/desafio/internal/api"
	"github.com/dhanush0x96c/desafio/internal/ctxutil"
	"github.com/dhanush0x96c/desafio/internal/db"
	"github.com/dhanush0x96c/desafio/internal/mappers"
	"github.com/dhanush0x96c/desafio/internal/respond"
)

// Profiles groups handlers for user profile endpoints.
type Profiles struct {
	Q *db.Queries
}

// GetByUsername handles GET /users/{username}.
func (h *Profiles) GetByUsername(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	if username == "" {
		respond.Error(w, http.StatusBadRequest, "bad_request", "Missing username")
		return
	}

	profile, err := h.Q.GetProfileByUsername(r.Context(), username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respond.Error(w, http.StatusNotFound, "not_found", "User not found")
			return
		}
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to fetch profile")
		return
	}

	stats, err := h.Q.GetProfileStats(r.Context(), profile.ID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to fetch profile stats")
		return
	}

	respond.JSON(w, http.StatusOK, mappers.Profile(profile, &stats))
}

// GetMe handles GET /me (authenticated).
func (h *Profiles) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := ctxutil.GetUserID(r.Context())
	if !ok {
		respond.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}

	profile, err := h.Q.GetProfileByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respond.Error(w, http.StatusNotFound, "not_found", "Profile not found")
			return
		}
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to fetch profile")
		return
	}

	stats, err := h.Q.GetProfileStats(r.Context(), profile.ID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to fetch profile stats")
		return
	}

	respond.JSON(w, http.StatusOK, mappers.Profile(profile, &stats))
}

// GetUserCommits handles GET /users/{username}/commits.
func (h *Profiles) GetUserCommits(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	if username == "" {
		respond.Error(w, http.StatusBadRequest, "bad_request", "Missing username")
		return
	}

	profile, err := h.Q.GetProfileByUsername(r.Context(), username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respond.Error(w, http.StatusNotFound, "not_found", "User not found")
			return
		}
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to fetch profile")
		return
	}

	page, pageSize := queryParamInt(r, "page"), queryParamInt(r, "page_size")
	limit, offset, normPage, normSize := mappers.Pagination(page, pageSize)

	statusFilter := parseStatusFilter(r)

	rows, err := h.Q.ListCommitsByUserID(r.Context(), db.ListCommitsByUserIDParams{
		UserID: profile.ID,
		Limit:  limit,
		Offset: offset,
		Status: statusFilter,
	})
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to list commits")
		return
	}

	total, err := h.Q.CountCommitsByUserID(r.Context(), db.CountCommitsByUserIDParams{
		UserID: profile.ID,
		Status: statusFilter,
	})
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to count commits")
		return
	}

	commits := mappers.Commits(rows, func(_ db.DesafioCommit) string { return profile.Username })

	respond.JSON(w, http.StatusOK, api.CommitPage{
		Data: commits,
		Meta: mappers.PageMeta(total, normPage, normSize),
	})
}

func queryParamInt(r *http.Request, key string) *int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return nil
	}
	return &n
}

func parseStatusFilter(r *http.Request) db.NullDesafioCommitStatus {
	v := r.URL.Query().Get("status")
	if v == "" {
		return db.NullDesafioCommitStatus{}
	}
	s := db.DesafioCommitStatus(v)
	return db.NullDesafioCommitStatus{DesafioCommitStatus: s, Valid: true}
}
