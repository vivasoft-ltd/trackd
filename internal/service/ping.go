package service

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
)

type Members interface {
	Member(ctx context.Context, groupID, id uuid.UUID) (domain.Member, error)
	GroupOf(ctx context.Context, memberID uuid.UUID) (uuid.UUID, error)
}

type PingStore interface {
	MemberPings(ctx context.Context, groupID, memberID uuid.UUID, p domain.PingPagination) ([]domain.Ping, error)
	GroupPings(ctx context.Context, groupID uuid.UUID, p domain.PingPagination) ([]domain.Ping, error)
}

type PingQueue interface {
	Enqueue(ctx context.Context, p domain.Ping) (bool, error)
}

type PingPublisher interface {
	Publish(ctx context.Context, p domain.Ping) error
}

type PingService struct {
	members Members
	store   PingStore
	queue   PingQueue
	pub     PingPublisher
	now     func() time.Time

	mu         sync.Mutex
	lastMicros int64
}

func NewPingService(members Members, store PingStore, queue PingQueue, pub PingPublisher) *PingService {
	return &PingService{members: members, store: store, queue: queue, pub: pub, now: time.Now}
}

func (s *PingService) RegisterPing(ctx context.Context, p domain.Ping) (domain.Ping, error) {
	p.ReceivedAt = s.nextReceivedAt()

	groupID, err := s.members.GroupOf(ctx, p.MemberID)
	if err != nil {
		return domain.Ping{}, err
	}
	if groupID != p.GroupID {
		return domain.Ping{}, fmt.Errorf("%w: member does not belong to group", domain.ErrValidation)
	}

	added, err := s.queue.Enqueue(ctx, p)
	if err != nil {
		return domain.Ping{}, err
	}
	if !added {
		return domain.Ping{}, fmt.Errorf("%w: ping queue is full", domain.ErrUnavailable)
	}

	// the ping is already queued, so a publish error is only logged
	if err := s.pub.Publish(ctx, p); err != nil {
		slog.WarnContext(ctx, "cannot publish ping", "member_id", p.MemberID, "error", err)
	}
	return p, nil
}

// pings are keyed by received_at, so two pings in the same microsecond would clash
func (s *PingService) nextReceivedAt() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastMicros = max(s.now().UnixMicro(), s.lastMicros+1)
	return time.UnixMicro(s.lastMicros)
}

func (s *PingService) MemberPings(ctx context.Context, mp domain.MemberPings) (domain.MemberPings, error) {
	if _, err := s.members.Member(ctx, mp.GroupID, mp.ID); err != nil {
		return domain.MemberPings{}, err
	}

	pings, err := s.store.MemberPings(ctx, mp.GroupID, mp.ID, mp.Pagination)
	if err != nil {
		return domain.MemberPings{}, err
	}
	mp.Pings = pings
	mp.Pagination.NextCursor = time.Time{}
	if n := len(pings); n > 0 {
		mp.Pagination.NextCursor = pings[n-1].ReceivedAt
	}
	return mp, nil
}

func (s *PingService) GroupPings(ctx context.Context, gp domain.GroupPings) (domain.GroupPings, error) {
	pings, err := s.store.GroupPings(ctx, gp.ID, gp.Pagination)
	if err != nil {
		return domain.GroupPings{}, err
	}
	gp.Pings = pings
	gp.Pagination.NextCursor = time.Time{}
	gp.Pagination.NextCursorMemberID = uuid.Nil
	if n := len(pings); n > 0 {
		gp.Pagination.NextCursor = pings[n-1].ReceivedAt
		gp.Pagination.NextCursorMemberID = pings[n-1].MemberID
	}
	return gp, nil
}
