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

// Amendments groups handlers for amendment endpoints.
type Amendments struct {
	Q *db.Queries
}

// List handles GET /commits/{commit_id}/amendments.
func (h *Amendments) List(w http.ResponseWriter, r *http.Request) {
	commitID, ok := parseCommitID(w, r)
	if !ok {
		return
	}

	if _, err := h.Q.GetCommitByID(r.Context(), commitID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respond.Error(w, http.StatusNotFound, "not_found", "Commit not found")
			return
		}
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to fetch commit")
		return
	}

	rows, err := h.Q.ListAmendmentsByCommitID(r.Context(), commitID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to list amendments")
		return
	}

	respond.JSON(w, http.StatusOK, mappers.Amendments(rows))
}

// Create handles POST /commits/{commit_id}/amendments (authenticated, active only).
func (h *Amendments) Create(w http.ResponseWriter, r *http.Request) {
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
	if commit.Status != db.DesafioCommitStatusActive {
		respond.Error(w, http.StatusConflict, "conflict", "Amendments can only be added to active commits")
		return
	}

	var req api.CreateAmendmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "bad_request", "Invalid request body")
		return
	}

	if req.Reason == "" {
		respond.Error(w, http.StatusBadRequest, "bad_request", "Reason is required")
		return
	}
	if req.NewDeadline == nil && req.NewSuccessCondition == nil {
		respond.Error(w, http.StatusBadRequest, "bad_request", "At least one of new_deadline or new_success_condition is required")
		return
	}

	amendment, err := h.Q.CreateAmendment(r.Context(), db.CreateAmendmentParams{
		CommitID:            commitID,
		Reason:              req.Reason,
		NewDeadline:         mappers.ToPgTimestamptz(req.NewDeadline),
		NewSuccessCondition: mappers.ToPgText(req.NewSuccessCondition),
	})
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal_error", "Failed to create amendment")
		return
	}

	// Update the commit's effective terms.
	newDeadline := commit.Deadline
	if req.NewDeadline != nil {
		newDeadline = mappers.ToPgTimestamptz(req.NewDeadline)
	}
	newSC := commit.SuccessCondition
	if req.NewSuccessCondition != nil {
		newSC = mappers.ToPgText(req.NewSuccessCondition)
	}

	_ = h.Q.UpdateCommitTerms(r.Context(), db.UpdateCommitTermsParams{
		ID:               commitID,
		Deadline:         newDeadline,
		SuccessCondition: newSC,
	})

	respond.JSON(w, http.StatusCreated, mappers.Amendment(amendment))
}
