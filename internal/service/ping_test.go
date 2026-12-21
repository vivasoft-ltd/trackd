package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
)

var testNow = time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)

type fakeMembers map[uuid.UUID]uuid.UUID // member id -> group id

func (f fakeMembers) Member(_ context.Context, groupID, id uuid.UUID) (domain.Member, error) {
	if f[id] != groupID {
		return domain.Member{}, domain.ErrNotFound
	}
	return domain.Member{ID: id, GroupID: groupID}, nil
}

func (f fakeMembers) GroupOf(_ context.Context, id uuid.UUID) (uuid.UUID, error) {
	g, ok := f[id]
	if !ok {
		return uuid.Nil, domain.ErrNotFound
	}
	return g, nil
}

type fakeQueue struct {
	full   bool
	err    error
	queued int
}

func (f *fakeQueue) Enqueue(context.Context, domain.Ping) (bool, error) {
	if f.err != nil || f.full {
		return false, f.err
	}
	f.queued++
	return true, nil
}

type fakePublisher struct {
	err       error
	published int
}

func (f *fakePublisher) Publish(context.Context, domain.Ping) error {
	f.published++
	return f.err
}

type fakePingStore struct {
	pings []domain.Ping
	calls int
}

func (f *fakePingStore) MemberPings(context.Context, uuid.UUID, uuid.UUID, domain.PingPagination) ([]domain.Ping, error) {
	f.calls++
	return f.pings, nil
}

func (f *fakePingStore) GroupPings(context.Context, uuid.UUID, domain.PingPagination) ([]domain.Ping, error) {
	f.calls++
	return f.pings, nil
}

func TestPingService_RegisterPing(t *testing.T) {
	t.Parallel()

	groupID, memberID := uuid.New(), uuid.New()
	members := fakeMembers{memberID: groupID}
	ping := domain.Ping{MemberID: memberID, GroupID: groupID}

	tests := []struct {
		name          string
		ping          domain.Ping
		queue         fakeQueue
		pubErr        error
		wantErr       error
		wantPublished int
	}{
		{name: "queued and published", ping: ping, wantPublished: 1},
		{name: "publish error is not fatal", ping: ping, pubErr: errors.New("bus down"), wantPublished: 1},
		{name: "member of another group", ping: domain.Ping{MemberID: memberID, GroupID: uuid.New()}, wantErr: domain.ErrValidation},
		{name: "unknown member", ping: domain.Ping{MemberID: uuid.New(), GroupID: groupID}, wantErr: domain.ErrNotFound},
		{name: "queue full", ping: ping, queue: fakeQueue{full: true}, wantErr: domain.ErrUnavailable},
		{name: "queue error", ping: ping, queue: fakeQueue{err: errStore}, wantErr: errStore},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			queue, pub := tc.queue, &fakePublisher{err: tc.pubErr}
			s := NewPingService(members, &fakePingStore{}, &queue, pub)
			s.now = func() time.Time { return testNow }

			got, err := s.RegisterPing(t.Context(), tc.ping)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RegisterPing() error = %v, want %v", err, tc.wantErr)
			}
			if pub.published != tc.wantPublished {
				t.Errorf("published %d, want %d", pub.published, tc.wantPublished)
			}
			if err == nil && (queue.queued != 1 || !got.ReceivedAt.Equal(testNow)) {
				t.Errorf("queued %d with ReceivedAt %v, want 1 at %v", queue.queued, got.ReceivedAt, testNow)
			}
		})
	}
}

func TestPingService_nextReceivedAt(t *testing.T) {
	t.Parallel()

	s := NewPingService(fakeMembers{}, &fakePingStore{}, &fakeQueue{}, &fakePublisher{})
	s.now = func() time.Time { return testNow } // the clock does not move

	first, second := s.nextReceivedAt(), s.nextReceivedAt()
	if !second.Equal(first.Add(time.Microsecond)) {
		t.Errorf("second = %v, want first + 1µs", second)
	}
}

func TestPingService_MemberPings(t *testing.T) {
	t.Parallel()

	store := &fakePingStore{}
	s := NewPingService(fakeMembers{}, store, &fakeQueue{}, &fakePublisher{})

	_, err := s.MemberPings(t.Context(), domain.MemberPings{Member: domain.Member{ID: uuid.New(), GroupID: uuid.New()}})
	if !errors.Is(err, domain.ErrNotFound) || store.calls != 0 {
		t.Errorf("unknown member: error = %v and %d store calls, want ErrNotFound and 0", err, store.calls)
	}
}

func TestPingService_GroupPings(t *testing.T) {
	t.Parallel()

	lastMember, last := uuid.New(), testNow.Add(time.Minute)
	tests := []struct {
		name       string
		pings      []domain.Ping
		wantCursor time.Time
		wantMember uuid.UUID
	}{
		{name: "empty page"},
		{
			name:       "cursor is the last ping",
			pings:      []domain.Ping{{MemberID: uuid.New(), ReceivedAt: testNow}, {MemberID: lastMember, ReceivedAt: last}},
			wantCursor: last,
			wantMember: lastMember,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := NewPingService(fakeMembers{}, &fakePingStore{pings: tc.pings}, &fakeQueue{}, &fakePublisher{})
			req := domain.GroupPings{Pagination: domain.PingPagination{NextCursor: testNow, NextCursorMemberID: uuid.New()}}

			gp, err := s.GroupPings(t.Context(), req)
			if err != nil {
				t.Fatalf("GroupPings: %v", err)
			}
			if !gp.Pagination.NextCursor.Equal(tc.wantCursor) || gp.Pagination.NextCursorMemberID != tc.wantMember {
				t.Errorf("cursor = (%v, %s), want (%v, %s)", gp.Pagination.NextCursor, gp.Pagination.NextCursorMemberID, tc.wantCursor, tc.wantMember)
			}
		})
	}
}
