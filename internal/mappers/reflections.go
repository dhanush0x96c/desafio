package mappers

import (
	"github.com/dhanush0x96c/desafio/internal/api"
	"github.com/dhanush0x96c/desafio/internal/db"
)

// Reflection converts a db.DesafioReflection into an api.Reflection.
func Reflection(r db.DesafioReflection) api.Reflection {
	return api.Reflection{
		CommitId:  r.CommitID,
		Body:      r.Body,
		CreatedAt: timeVal(r.CreatedAt),
		UpdatedAt: timeVal(r.UpdatedAt),
	}
}
