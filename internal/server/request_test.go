package server

import (
	"errors"
	"testing"
	"time"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
)

var (
	testGroupID  = uuid.MustParse("0193c9a0-0000-7000-8000-000000000001")
	testMemberID = uuid.MustParse("0193c9a0-0000-7000-8000-000000000002")
)

func TestValidate(t *testing.T) {
	t.Parallel()

	other := uuid.New()
	md := map[string]any{"name": "a"}
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	page := func(p domain.PingPagination) *domain.GroupPings {
		return &domain.GroupPings{Group: domain.Group{ID: testGroupID}, Pagination: p}
	}
	member := domain.Member{ID: testMemberID, GroupID: testGroupID, Metadata: md}

	tests := []struct {
		name string
		err  error
		want error
	}{
		{"update group", validateUpdateGroup(domain.Group{ID: testGroupID, Metadata: md}, testGroupID), nil},
		{"update group id mismatch", validateUpdateGroup(domain.Group{ID: other, Metadata: md}, testGroupID), domain.ErrForbidden},
		{"update group without metadata", validateUpdateGroup(domain.Group{ID: testGroupID}, testGroupID), domain.ErrValidation},
		{"update member", validateUpdateMember(member, testGroupID, testMemberID), nil},
		{"update member id mismatch", validateUpdateMember(member, testGroupID, other), domain.ErrForbidden},
		{"create member group mismatch", validateCreateMember(domain.Member{GroupID: other}, testGroupID), domain.ErrForbidden},
		{"ping page", validateGroupPings(page(domain.PingPagination{Start: start, End: end}), testGroupID), nil},
		{"ping page without start", validateGroupPings(page(domain.PingPagination{End: end}), testGroupID), domain.ErrValidation},
		{"ping page start after end", validateGroupPings(page(domain.PingPagination{Start: end, End: start}), testGroupID), domain.ErrValidation},
		{"ping page limit too large", validateGroupPings(page(domain.PingPagination{Start: start, End: end, Limit: maxPageSize + 1}), testGroupID), domain.ErrValidation},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if !errors.Is(tc.err, tc.want) {
				t.Errorf("got %v, want %v", tc.err, tc.want)
			}
		})
	}
}

func TestValidateLimit(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ in, want int }{{0, defaultPageSize}, {50, 50}, {maxPageSize, maxPageSize}} {
		limit := tc.in
		if err := validateLimit(&limit); err != nil || limit != tc.want {
			t.Errorf("validateLimit(%d) = %d, %v; want %d", tc.in, limit, err, tc.want)
		}
	}
	for _, bad := range []int{-1, maxPageSize + 1} {
		if err := validateLimit(&bad); !errors.Is(err, domain.ErrValidation) {
			t.Errorf("validateLimit(%d) = %v, want ErrValidation", bad, err)
		}
	}
}
