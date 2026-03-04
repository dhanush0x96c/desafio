package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/dhanush0x96c/desafio/internal/api"
	"github.com/dhanush0x96c/desafio/internal/ctxutil"
	"github.com/dhanush0x96c/desafio/internal/db"
	"github.com/dhanush0x96c/desafio/internal/mappers"
	"github.com/dhanush0x96c/desafio/internal/respond"
)

// Commits groups handlers for commit endpoints.
type Commits struct {
	Q *db.Queries
}

// List handles GET /commits.
func (h *Commits) List(w http.ResponseWriter, r *http.Request) {
	page, pageSize := queryParamInt(r, "page"), queryParamInt(r, "page_size")
	limit, offset, normPage, normSize := mappers.Pagination(page, pageSize)
	statusFilter := parseStatusFilter(r)

	rows, err := h.Q.ListPublicCommits(r.Context(), db.ListPublicCommitsParams{
		Limit:  limit,
		Offset: offset,
		Status: statusFilter,
	})
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to list commits")
		return
	}

	total, err := h.Q.CountPublicCommits(r.Context(), statusFilter)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to count commits")
		return
	}

	// Build a username cache for the commits in this page.
	commits := mappers.Commits(rows, func(c db.DesafioCommit) string {
		p, err := h.Q.GetProfileByID(r.Context(), c.UserID)
		if err != nil {
			return ""
		}
		return p.Username
	})

	respond.JSON(w, http.StatusOK, api.CommitPage{
		Data: commits,
		Meta: mappers.PageMeta(total, normPage, normSize),
	})
}

// Create handles POST /commits (authenticated).
func (h *Commits) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := ctxutil.GetUserID(r.Context())
	if !ok {
		respond.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}

	var req api.CreateCommitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "bad_request", "Invalid request body")
		return
	}

	if req.Title == "" {
		respond.Error(w, http.StatusBadRequest, "bad_request", "Title is required")
		return
	}

	commit, err := h.Q.CreateCommit(r.Context(), db.CreateCommitParams{
		UserID:           userID,
		Title:            req.Title,
		Description:      mappers.ToPgText(req.Description),
		Deadline:         mappers.ToPgTimestamptz(req.Deadline),
		SuccessCondition: mappers.ToPgText(req.SuccessCondition),
	})
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to create commit")
		return
	}

	username := usernameForUser(r, h.Q, userID)
	respond.JSON(w, http.StatusCreated, mappers.Commit(commit, username))
}

// Get handles GET /commits/{commit_id}.
func (h *Commits) Get(w http.ResponseWriter, r *http.Request) {
	commitID, ok := parseCommitID(w, r)
	if !ok {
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

	username := usernameForUser(r, h.Q, commit.UserID)
	out := mappers.Commit(commit, username)

	count, err := h.Q.CountAmendmentsByCommitID(r.Context(), commitID)
	if err == nil {
		c := int(count)
		out.AmendmentsCount = &c
	}

	ref, err := h.Q.GetReflectionByCommitID(r.Context(), commitID)
	if err == nil {
		mapped := mappers.Reflection(ref)
		out.Reflection = &mapped
	}

	respond.JSON(w, http.StatusOK, out)
}

// Update handles PATCH /commits/{commit_id} (authenticated, draft only).
func (h *Commits) Update(w http.ResponseWriter, r *http.Request) {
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
	if commit.Status != db.DesafioCommitStatusDraft {
		respond.Error(w, http.StatusConflict, "conflict", "Only draft commits can be updated")
		return
	}

	var req api.UpdateCommitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "bad_request", "Invalid request body")
		return
	}

	// Merge: keep existing values for fields not provided.
	title := commit.Title
	if req.Title != nil {
		title = *req.Title
	}
	desc := commit.Description
	if req.Description != nil {
		desc = mappers.ToPgText(req.Description)
	}
	deadline := commit.Deadline
	if req.Deadline != nil {
		deadline = mappers.ToPgTimestamptz(req.Deadline)
	}
	sc := commit.SuccessCondition
	if req.SuccessCondition != nil {
		sc = mappers.ToPgText(req.SuccessCondition)
	}

	updated, err := h.Q.UpdateDraftCommit(r.Context(), db.UpdateDraftCommitParams{
		ID:               commitID,
		Title:            title,
		Description:      desc,
		Deadline:         deadline,
		SuccessCondition: sc,
	})
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to update commit")
		return
	}

	username := usernameForUser(r, h.Q, userID)
	respond.JSON(w, http.StatusOK, mappers.Commit(updated, username))
}

// Delete handles DELETE /commits/{commit_id} (authenticated, draft only).
func (h *Commits) Delete(w http.ResponseWriter, r *http.Request) {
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
	if commit.Status != db.DesafioCommitStatusDraft {
		respond.Error(w, http.StatusConflict, "conflict", "Only draft commits can be deleted")
		return
	}

	if err := h.Q.DeleteCommit(r.Context(), commitID); err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to delete commit")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Activate handles POST /commits/{commit_id}/activate (authenticated, draft → active).
func (h *Commits) Activate(w http.ResponseWriter, r *http.Request) {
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
	if commit.Status != db.DesafioCommitStatusDraft {
		respond.Error(w, http.StatusConflict, "conflict", "Only draft commits can be activated")
		return
	}
	if !commit.Deadline.Valid {
		respond.Error(w, http.StatusBadRequest, "bad_request", "A deadline is required before activation")
		return
	}

	activated, err := h.Q.ActivateCommit(r.Context(), commitID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to activate commit")
		return
	}

	username := usernameForUser(r, h.Q, userID)
	respond.JSON(w, http.StatusOK, mappers.Commit(activated, username))
}

// Resolve handles POST /commits/{commit_id}/resolve (authenticated, awaiting_resolution).
func (h *Commits) Resolve(w http.ResponseWriter, r *http.Request) {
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
	if commit.Status != db.DesafioCommitStatusAwaitingResolution {
		respond.Error(w, http.StatusConflict, "conflict", "Only commits awaiting resolution can be resolved")
		return
	}

	var req api.ResolveCommitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "bad_request", "Invalid request body")
		return
	}

	if !req.Outcome.Valid() {
		respond.Error(w, http.StatusBadRequest, "bad_request", "Outcome must be 'delivered' or 'missed'")
		return
	}
	if req.Reflection == "" {
		respond.Error(w, http.StatusBadRequest, "bad_request", "Reflection body is required")
		return
	}

	resolved, err := h.Q.ResolveCommit(r.Context(), db.ResolveCommitParams{
		ID:     commitID,
		Status: db.DesafioCommitStatus(req.Outcome),
	})
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to resolve commit")
		return
	}

	ref, err := h.Q.CreateReflection(r.Context(), db.CreateReflectionParams{
		CommitID: commitID,
		Body:     req.Reflection,
	})
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to create reflection")
		return
	}

	username := usernameForUser(r, h.Q, userID)
	out := mappers.Commit(resolved, username)
	mapped := mappers.Reflection(ref)
	out.Reflection = &mapped

	respond.JSON(w, http.StatusOK, out)
}

// parseCommitID extracts and validates the commit_id path parameter.
func parseCommitID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	raw := r.PathValue("commit_id")
	id, err := uuid.Parse(raw)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "bad_request", "Invalid commit ID")
		return uuid.UUID{}, false
	}
	return id, true
}

func usernameForUser(r *http.Request, q *db.Queries, userID uuid.UUID) string {
	p, err := q.GetProfileByID(r.Context(), userID)
	if err != nil {
		return ""
	}
	return p.Username
}
