package repository

import (
	"context"
	"fmt"

	"github.com/vivasoft-ltd/trackd/config"

	"github.com/allegro/bigcache/v3"
	"github.com/google/uuid"
)

const memberCacheEntrySize = 64

// best effort: any error counts as a miss
type MemberCache struct {
	c *bigcache.BigCache
}

func NewMemberCache(ctx context.Context, cfg config.InMemCacheConfig) (*MemberCache, error) {
	c, err := bigcache.New(ctx, bigcache.Config{
		Shards:             cfg.Shards,
		LifeWindow:         cfg.LifeWindow,
		CleanWindow:        cfg.CleanWindow,
		MaxEntriesInWindow: cfg.MaxEntriesInWindow,
		HardMaxCacheSize:   cfg.HardMaxCacheSize,
		MaxEntrySize:       memberCacheEntrySize,
		Verbose:            cfg.Verbose,
	})
	if err != nil {
		return nil, fmt.Errorf("create member cache: %w", err)
	}
	return &MemberCache{c: c}, nil
}

func (m *MemberCache) GroupOf(memberID uuid.UUID) (uuid.UUID, bool) {
	b, err := m.c.Get(memberID.String())
	if err != nil {
		return uuid.Nil, false
	}
	groupID, err := uuid.FromBytes(b)
	if err != nil {
		return uuid.Nil, false
	}
	return groupID, true
}

func (m *MemberCache) Set(memberID, groupID uuid.UUID) {
	_ = m.c.Set(memberID.String(), groupID[:])
}

func (m *MemberCache) Delete(memberID uuid.UUID) {
	_ = m.c.Delete(memberID.String())
}

func (m *MemberCache) Close() error {
	return m.c.Close()
}
