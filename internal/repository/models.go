package repository

import (
	"time"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type groupModel struct {
	bun.BaseModel `bun:"table:member_groups,alias:mg"`

	ID        uuid.UUID      `bun:"id,type:uuid,pk"`
	Metadata  map[string]any `bun:"metadata,type:jsonb"`
	CreatedAt time.Time      `bun:"created_at,notnull,default:now()"`
	DeletedAt *time.Time     `bun:"deleted_at"`
}

type memberModel struct {
	bun.BaseModel `bun:"table:members,alias:m"`

	ID        uuid.UUID      `bun:"id,type:uuid,pk"`
	GroupID   uuid.UUID      `bun:"group_id,type:uuid,notnull"`
	Metadata  map[string]any `bun:"metadata,type:jsonb"`
	CreatedAt time.Time      `bun:"created_at,notnull,default:now()"`
	DeletedAt *time.Time     `bun:"deleted_at"`
}

type pingModel struct {
	bun.BaseModel `bun:"table:pings"`

	MemberID   uuid.UUID      `bun:"member_id,type:uuid,notnull"`
	GroupID    uuid.UUID      `bun:"group_id,type:uuid,notnull"`
	Lat        float64        `bun:"lat,notnull"`
	Lng        float64        `bun:"lng,notnull"`
	Metadata   map[string]any `bun:"metadata,type:jsonb"`
	ReceivedAt time.Time      `bun:"received_at,notnull,default:now()"`
}

func nilIfEmpty(md map[string]any) map[string]any {
	if len(md) == 0 {
		return nil
	}
	return md
}

func toGroupModel(g domain.Group) groupModel {
	return groupModel{ID: g.ID, Metadata: nilIfEmpty(g.Metadata), CreatedAt: g.CreatedAt}
}

func (m groupModel) toDomain() domain.Group {
	return domain.Group{ID: m.ID, Metadata: m.Metadata, CreatedAt: m.CreatedAt}
}

func toMemberModel(m domain.Member) memberModel {
	return memberModel{ID: m.ID, GroupID: m.GroupID, Metadata: nilIfEmpty(m.Metadata), CreatedAt: m.CreatedAt}
}

func (m memberModel) toDomain() domain.Member {
	md := m.Metadata
	if md == nil {
		md = map[string]any{}
	}
	return domain.Member{ID: m.ID, GroupID: m.GroupID, Metadata: md, CreatedAt: m.CreatedAt}
}

// p must be validated first, so lat and lng are set
func toPingModel(p domain.Ping) pingModel {
	return pingModel{MemberID: p.MemberID, GroupID: p.GroupID, Lat: *p.Lat, Lng: *p.Lng, ReceivedAt: p.ReceivedAt}
}

func (m pingModel) toDomain() domain.Ping {
	return domain.Ping{
		MemberID:   m.MemberID,
		GroupID:    m.GroupID,
		ReceivedAt: m.ReceivedAt,
		LatLong:    domain.LatLong{Lat: &m.Lat, Lng: &m.Lng},
	}
}
