package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/dhanush0x96c/desafio/internal/api"
	"github.com/dhanush0x96c/desafio/internal/ctxutil"
	"github.com/dhanush0x96c/desafio/internal/db"
	"github.com/dhanush0x96c/desafio/internal/mappers"
	"github.com/dhanush0x96c/desafio/internal/respond"
)

// Reflections groups handlers for reflection endpoints.
type Reflections struct {
	Q *db.Queries
}

// Get handles GET /commits/{commit_id}/reflection.
func (h *Reflections) Get(w http.ResponseWriter, r *http.Request) {
	commitID, ok := parseCommitID(w, r)
	if !ok {
		return
	}

	ref, err := h.Q.GetReflectionByCommitID(r.Context(), commitID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respond.Error(w, http.StatusNotFound, "not_found", "Reflection not found")
			return
		}
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to fetch reflection")
		return
	}

	respond.JSON(w, http.StatusOK, mappers.Reflection(ref))
}

// Update handles PATCH /commits/{commit_id}/reflection (authenticated, owner only).
func (h *Reflections) Update(w http.ResponseWriter, r *http.Request) {
	commitID, ok := parseCommitID(w, r)
	if !ok {
		return
	}

	userID, ok := ctxutil.GetUserID(r.Context())
	if !ok {
		respond.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}

	commit, err := h.Q.GetCommitByID(r.Context(), commitID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respond.Error(w, http.StatusNotFound, "not_found", "Commit not found")
			return
		}
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to fetch commit")
		return
	}

	if commit.UserID != userID {
		respond.Error(w, http.StatusForbidden, "forbidden", "You do not own this commit")
		return
	}

	var req api.UpdateReflectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "bad_request", "Invalid request body")
		return
	}

	if req.Body == "" {
		respond.Error(w, http.StatusBadRequest, "bad_request", "Reflection body is required")
		return
	}

	ref, err := h.Q.UpdateReflection(r.Context(), db.UpdateReflectionParams{
		CommitID: commitID,
		Body:     req.Body,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respond.Error(w, http.StatusNotFound, "not_found", "Reflection not found")
			return
		}
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to update reflection")
		return
	}

	respond.JSON(w, http.StatusOK, mappers.Reflection(ref))
}
