package server

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestTrackTokens(t *testing.T) {
	t.Parallel()

	const appKey = "0123456789abcdef0123456789abcdef"
	gID, mID, otherID := uuid.New(), uuid.New(), uuid.New()
	issuedAt := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)

	newTokens := func(key string, at time.Time) TrackTokens {
		tt := NewTrackTokens(key, time.Minute)
		tt.now = func() time.Time { return at }
		return tt
	}

	token, exp, err := newTokens(appKey, issuedAt).Issue(gID, mID)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if want := issuedAt.Add(time.Minute); !exp.Equal(want) {
		t.Fatalf("expires at %v, want %v", exp, want)
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token has %d parts, want 3", len(parts))
	}
	otherGroup, _, err := newTokens(appKey, issuedAt).Issue(otherID, mID)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	swapped := strings.Join([]string{parts[0], strings.Split(otherGroup, ".")[1], parts[2]}, ".")

	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, trackClaims{
		GroupID: gID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   mID.String(),
			ExpiresAt: jwt.NewNumericDate(issuedAt.Add(time.Minute)),
		},
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("sign none: %v", err)
	}

	tests := []struct {
		name    string
		token   string
		key     string
		at      time.Time
		gID     uuid.UUID
		mID     uuid.UUID
		wantErr bool
	}{
		{name: "valid", token: token, key: appKey, at: issuedAt.Add(30 * time.Second), gID: gID, mID: mID},
		{name: "expired", token: token, key: appKey, at: issuedAt.Add(time.Minute), gID: gID, mID: mID, wantErr: true},
		{name: "other member", token: token, key: appKey, at: issuedAt, gID: gID, mID: otherID, wantErr: true},
		{name: "other group", token: token, key: appKey, at: issuedAt, gID: otherID, mID: mID, wantErr: true},
		{name: "different app key", token: token, key: appKey + "x", at: issuedAt, gID: gID, mID: mID, wantErr: true},
		{name: "payload swapped", token: swapped, key: appKey, at: issuedAt, gID: otherID, mID: mID, wantErr: true},
		{name: "unsigned alg none", token: unsigned, key: appKey, at: issuedAt, gID: gID, mID: mID, wantErr: true},
		{name: "truncated", token: token[:len(token)-4], key: appKey, at: issuedAt, gID: gID, mID: mID, wantErr: true},
		{name: "garbage", token: "!!!", key: appKey, at: issuedAt, gID: gID, mID: mID, wantErr: true},
		{name: "empty", token: "", key: appKey, at: issuedAt, gID: gID, mID: mID, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := newTokens(tc.key, tc.at).Verify(tc.token, tc.gID, tc.mID)
			if tc.wantErr {
				if !errors.Is(err, domain.ErrUnauthorized) {
					t.Fatalf("got %v, want ErrUnauthorized", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("got %v, want nil", err)
			}
		})
	}
}
