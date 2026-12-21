package domain

import (
	"time"

	"github.com/google/uuid"
)

type Group struct {
	ID        uuid.UUID      `json:"id" param:"group_id"`
	Metadata  map[string]any `json:"metadata,omitempty,omitzero"`
	CreatedAt time.Time      `json:"created_at,omitzero"`
}

type GroupInfo struct {
	Group
	Pagination EntityPagination `json:"pagination"`
	Members    []Member         `json:"members"`
}

type GroupPings struct {
	Group
	Pings      []Ping         `json:"pings"`
	Pagination PingPagination `json:"pagination"`
}

type Member struct {
	ID        uuid.UUID      `json:"id"`
	GroupID   uuid.UUID      `json:"group_id"`
	Metadata  map[string]any `json:"metadata,omitempty,omitzero"`
	CreatedAt time.Time      `json:"created_at,omitzero"`
}

type MemberPings struct {
	Member
	Pings      []Ping         `json:"pings"`
	Pagination PingPagination `json:"pagination"`
}
