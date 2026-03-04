package mappers

import (
	"github.com/dhanush0x96c/desafio/internal/api"
	"github.com/dhanush0x96c/desafio/internal/db"
)

// Amendment converts a db.DesafioAmendment into an api.Amendment.
func Amendment(a db.DesafioAmendment) api.Amendment {
	return api.Amendment{
		Id:                  a.ID,
		CommitId:            a.CommitID,
		Reason:              a.Reason,
		NewDeadline:         timePtr(a.NewDeadline),
		NewSuccessCondition: textPtr(a.NewSuccessCondition),
		CreatedAt:           timeVal(a.CreatedAt),
	}
}

// Amendments converts a slice of db.DesafioAmendment.
func Amendments(rows []db.DesafioAmendment) []api.Amendment {
	out := make([]api.Amendment, len(rows))
	for i, r := range rows {
		out[i] = Amendment(r)
	}
	return out
}
