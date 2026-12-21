package domain

import (
	"time"

	"github.com/google/uuid"
)

type EntityPagination struct {
	Limit      int       `json:"limit"`
	Cursor     uuid.UUID `json:"cursor"`
	NextCursor uuid.UUID `json:"next_cursor"`
}

type PingPagination struct {
	Limit      int       `json:"limit"`
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	Cursor     time.Time `json:"cursor"`
	NextCursor time.Time `json:"next_cursor"`

	CursorMemberID     uuid.UUID `json:"cursor_member_id,omitzero"`
	NextCursorMemberID uuid.UUID `json:"next_cursor_member_id,omitzero"`
}
