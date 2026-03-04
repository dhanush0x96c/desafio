package mappers

import (
	"github.com/dhanush0x96c/desafio/internal/api"
	"github.com/dhanush0x96c/desafio/internal/db"
)

// Profile converts a db.DesafioProfile and optional stats into an api.UserProfile.
func Profile(p db.DesafioProfile, stats *db.GetProfileStatsRow) api.UserProfile {
	out := api.UserProfile{
		Id:          p.ID,
		Username:    p.Username,
		DisplayName: textPtr(p.DisplayName),
		Bio:         textPtr(p.Bio),
		CreatedAt:   timeVal(p.CreatedAt),
	}
	if stats != nil {
		out.Stats = ProfileStats(*stats)
	}
	return out
}

// ProfileStats converts a db.GetProfileStatsRow into an *api.UserStats.
func ProfileStats(s db.GetProfileStatsRow) *api.UserStats {
	st := &api.UserStats{
		Total:     int(s.Total),
		Active:    int(s.Active),
		Delivered: int(s.Delivered),
		Missed:    int(s.Missed),
		Ghosted:   int(s.Ghosted),
	}
	resolved := s.Delivered + s.Missed + s.Ghosted
	if resolved > 0 {
		rate := float32(s.Delivered) / float32(resolved)
		st.DeliveryRate = &rate
	}
	return st
}
