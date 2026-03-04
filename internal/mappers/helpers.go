package mappers

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// timePtr converts a pgtype.Timestamptz to *time.Time, returning nil when invalid.
func timePtr(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time.UTC()
	return &t
}

// timeVal converts a pgtype.Timestamptz to time.Time (zero value when invalid).
func timeVal(ts pgtype.Timestamptz) time.Time {
	if !ts.Valid {
		return time.Time{}
	}
	return ts.Time.UTC()
}

// textPtr converts a pgtype.Text to *string, returning nil when invalid.
func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

// ToPgText converts *string to pgtype.Text.
func ToPgText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// ToPgTimestamptz converts *time.Time to pgtype.Timestamptz.
func ToPgTimestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}
