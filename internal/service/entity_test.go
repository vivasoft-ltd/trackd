package service

import (
	"context"
	"errors"
	"testing"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
)

var errStore = errors.New("store down")

// unset methods panic, so a test fails loudly if it calls one
type fakeEntityStore struct {
	EntityStore
	members     map[uuid.UUID]domain.Member
	page        []domain.Member
	memberCalls int
	err         error
}

func (f *fakeEntityStore) GroupInfo(context.Context, uuid.UUID, domain.EntityPagination) (domain.GroupInfo, error) {
	return domain.GroupInfo{Members: f.page}, f.err
}

func (f *fakeEntityStore) CreateMember(_ context.Context, m domain.Member) error {
	if f.err == nil {
		f.members[m.ID] = m
	}
	return f.err
}

func (f *fakeEntityStore) DeleteMember(_ context.Context, _, id uuid.UUID) error {
	if f.err == nil {
		delete(f.members, id)
	}
	return f.err
}

func (f *fakeEntityStore) Member(_ context.Context, id uuid.UUID) (domain.Member, error) {
	f.memberCalls++
	m, ok := f.members[id]
	if !ok {
		return domain.Member{}, domain.ErrNotFound
	}
	return m, nil
}

type fakeMemberCache map[uuid.UUID]uuid.UUID

func (f fakeMemberCache) GroupOf(id uuid.UUID) (uuid.UUID, bool) { g, ok := f[id]; return g, ok }
func (f fakeMemberCache) Set(id, groupID uuid.UUID)              { f[id] = groupID }
func (f fakeMemberCache) Delete(id uuid.UUID)                    { delete(f, id) }

func newEntityService() (*EntityService, *fakeEntityStore, fakeMemberCache) {
	store := &fakeEntityStore{members: map[uuid.UUID]domain.Member{}}
	cache := fakeMemberCache{}
	return NewEntityService(store, cache), store, cache
}

func TestEntityService_GroupInfo(t *testing.T) {
	t.Parallel()

	last := uuid.New()
	tests := []struct {
		name string
		page []domain.Member
		want uuid.UUID
	}{
		{name: "empty page", want: uuid.Nil},
		{name: "cursor is the last member", page: []domain.Member{{ID: uuid.New()}, {ID: last}}, want: last},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s, store, _ := newEntityService()
			store.page = tc.page
			gi, err := s.GroupInfo(t.Context(), uuid.New(), domain.EntityPagination{NextCursor: uuid.New()})
			if err != nil {
				t.Fatalf("GroupInfo: %v", err)
			}
			if gi.Pagination.NextCursor != tc.want {
				t.Errorf("NextCursor = %s, want %s", gi.Pagination.NextCursor, tc.want)
			}
		})
	}
}

func TestEntityService_memberCache(t *testing.T) {
	t.Parallel()

	s, store, cache := newEntityService()
	groupID := uuid.New()

	m, err := s.AddMember(t.Context(), groupID, nil)
	if err != nil {
		t.Fatalf("AddMember: %v", err)
	}
	if got, err := s.GroupOf(t.Context(), m.ID); err != nil || got != groupID {
		t.Fatalf("GroupOf() = %s, %v; want %s", got, err, groupID)
	}
	if store.memberCalls != 0 {
		t.Errorf("GroupOf queried the store %d times, want 0 after AddMember", store.memberCalls)
	}

	if err := s.RemoveMember(t.Context(), groupID, m.ID); err != nil {
		t.Fatalf("RemoveMember: %v", err)
	}
	if _, ok := cache[m.ID]; ok {
		t.Error("removed member is still cached")
	}

	store.err = errStore
	if _, err := s.AddMember(t.Context(), groupID, nil); !errors.Is(err, errStore) {
		t.Fatalf("AddMember() error = %v, want %v", err, errStore)
	}
	if len(cache) != 0 {
		t.Error("failed AddMember was cached")
	}
}

func TestEntityService_GroupOf(t *testing.T) {
	t.Parallel()

	s, store, cache := newEntityService()
	m := domain.Member{ID: uuid.New(), GroupID: uuid.New()}
	store.members[m.ID] = m

	if got, err := s.GroupOf(t.Context(), m.ID); err != nil || got != m.GroupID {
		t.Fatalf("GroupOf() = %s, %v; want %s", got, err, m.GroupID)
	}
	if cache[m.ID] != m.GroupID {
		t.Error("cache miss did not fill the cache")
	}
}

func TestEntityService_Member(t *testing.T) {
	t.Parallel()

	s, store, _ := newEntityService()
	m := domain.Member{ID: uuid.New(), GroupID: uuid.New()}
	store.members[m.ID] = m

	if _, err := s.Member(t.Context(), m.GroupID, m.ID); err != nil {
		t.Errorf("member of its own group: %v", err)
	}
	if _, err := s.Member(t.Context(), uuid.New(), m.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("member of another group: error = %v, want ErrNotFound", err)
	}
}
