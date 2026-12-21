package service

import (
	"context"
	"fmt"
	"time"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
)

type EntityStore interface {
	CreateGroup(ctx context.Context, g domain.Group) error
	UpdateGroup(ctx context.Context, id uuid.UUID, metadata map[string]any) error
	DeleteGroup(ctx context.Context, id uuid.UUID) error
	GroupInfo(ctx context.Context, id uuid.UUID, p domain.EntityPagination) (domain.GroupInfo, error)

	CreateMember(ctx context.Context, m domain.Member) error
	UpdateMember(ctx context.Context, groupID, id uuid.UUID, metadata map[string]any) error
	DeleteMember(ctx context.Context, groupID, id uuid.UUID) error
	Member(ctx context.Context, id uuid.UUID) (domain.Member, error)
}

type MemberCache interface {
	GroupOf(memberID uuid.UUID) (uuid.UUID, bool)
	Set(memberID, groupID uuid.UUID)
	Delete(memberID uuid.UUID)
}

type EntityService struct {
	store EntityStore
	cache MemberCache
	now   func() time.Time
	newID func() (uuid.UUID, error)
}

func NewEntityService(store EntityStore, cache MemberCache) *EntityService {
	return &EntityService{store: store, cache: cache, now: time.Now, newID: uuid.NewV7}
}

func (s *EntityService) CreateGroup(ctx context.Context, metadata map[string]any) (domain.Group, error) {
	id, err := s.newID()
	if err != nil {
		return domain.Group{}, fmt.Errorf("new group id: %w", err)
	}
	if metadata == nil {
		metadata = map[string]any{}
	}

	g := domain.Group{ID: id, Metadata: metadata, CreatedAt: s.now()}
	if err := s.store.CreateGroup(ctx, g); err != nil {
		return domain.Group{}, err
	}
	return g, nil
}

func (s *EntityService) UpdateGroup(ctx context.Context, g domain.Group) (domain.Group, error) {
	if err := s.store.UpdateGroup(ctx, g.ID, g.Metadata); err != nil {
		return domain.Group{}, err
	}
	return g, nil
}

func (s *EntityService) DeleteGroup(ctx context.Context, id uuid.UUID) error {
	return s.store.DeleteGroup(ctx, id)
}

func (s *EntityService) GroupInfo(ctx context.Context, id uuid.UUID, p domain.EntityPagination) (domain.GroupInfo, error) {
	gi, err := s.store.GroupInfo(ctx, id, p)
	if err != nil {
		return domain.GroupInfo{}, err
	}
	gi.Pagination.NextCursor = uuid.Nil
	if n := len(gi.Members); n > 0 {
		gi.Pagination.NextCursor = gi.Members[n-1].ID
	}
	return gi, nil
}

func (s *EntityService) AddMember(ctx context.Context, groupID uuid.UUID, metadata map[string]any) (domain.Member, error) {
	id, err := s.newID()
	if err != nil {
		return domain.Member{}, fmt.Errorf("new member id: %w", err)
	}
	if metadata == nil {
		metadata = map[string]any{}
	}

	m := domain.Member{ID: id, GroupID: groupID, Metadata: metadata, CreatedAt: s.now()}
	if err := s.store.CreateMember(ctx, m); err != nil {
		return domain.Member{}, err
	}
	s.cache.Set(m.ID, m.GroupID)
	return m, nil
}

func (s *EntityService) UpdateMember(ctx context.Context, groupID, id uuid.UUID, metadata map[string]any) error {
	return s.store.UpdateMember(ctx, groupID, id, metadata)
}

func (s *EntityService) RemoveMember(ctx context.Context, groupID, id uuid.UUID) error {
	if err := s.store.DeleteMember(ctx, groupID, id); err != nil {
		return err
	}
	s.cache.Delete(id)
	return nil
}

func (s *EntityService) Member(ctx context.Context, groupID, id uuid.UUID) (domain.Member, error) {
	m, err := s.store.Member(ctx, id)
	if err != nil {
		return domain.Member{}, err
	}
	if m.GroupID != groupID {
		return domain.Member{}, fmt.Errorf("member %s in group %s: %w", id, groupID, domain.ErrNotFound)
	}
	return m, nil
}

func (s *EntityService) GroupOf(ctx context.Context, memberID uuid.UUID) (uuid.UUID, error) {
	if groupID, ok := s.cache.GroupOf(memberID); ok {
		return groupID, nil
	}
	m, err := s.store.Member(ctx, memberID)
	if err != nil {
		return uuid.Nil, err
	}
	s.cache.Set(memberID, m.GroupID)
	return m.GroupID, nil
}
