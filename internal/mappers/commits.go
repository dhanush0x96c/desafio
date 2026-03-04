package mappers

import (
	"github.com/dhanush0x96c/desafio/internal/api"
	"github.com/dhanush0x96c/desafio/internal/db"
)

// Commit converts a db.DesafioCommit into an api.Commit.
// Username and optional nested resources (reflection, amendments count) are
// set by the caller since they require additional queries.
func Commit(c db.DesafioCommit, username string) api.Commit {
	out := api.Commit{
		Id:          c.ID,
		UserId:      c.UserID,
		Username:    username,
		Title:       c.Title,
		Description: textPtr(c.Description),
		Status:      api.CommitStatus(c.Status),
		ActivatedAt: timePtr(c.ActivatedAt),
		ResolvedAt:  timePtr(c.ResolvedAt),
		CreatedAt:   timeVal(c.CreatedAt),
		UpdatedAt:   timeVal(c.UpdatedAt),
	}

	// Populate terms when the commit has been activated.
	if c.ActivatedAt.Valid {
		out.Terms = &api.CommitTerms{
			Original: api.TermsSnapshot{
				Deadline:         timePtr(c.OriginalDeadline),
				SuccessCondition: textPtr(c.OriginalSuccessCondition),
			},
			Effective: api.TermsSnapshot{
				Deadline:         timePtr(c.Deadline),
				SuccessCondition: textPtr(c.SuccessCondition),
			},
		}
	}

	return out
}

// Commits converts a slice of db.DesafioCommit using a username lookup function.
func Commits(rows []db.DesafioCommit, usernameFn func(c db.DesafioCommit) string) []api.Commit {
	out := make([]api.Commit, len(rows))
	for i, r := range rows {
		out[i] = Commit(r, usernameFn(r))
	}
	return out
}
