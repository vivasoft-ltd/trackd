package server

import (
	"fmt"
	"time"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type trackClaims struct {
	GroupID string `json:"gid"`
	jwt.RegisteredClaims
}

type TrackTokens struct {
	key []byte
	ttl time.Duration
	now func() time.Time
}

func NewTrackTokens(appKey string, ttl time.Duration) TrackTokens {
	return TrackTokens{
		key: []byte(appKey),
		ttl: ttl,
		now: time.Now,
	}
}

func (t TrackTokens) Issue(gID, mID uuid.UUID) (string, time.Time, error) {
	now := t.now()
	exp := now.Add(t.ttl).Truncate(time.Second)

	claims := trackClaims{
		GroupID: gID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   mID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.key)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign track token: %w", err)
	}
	return token, exp, nil
}

func (t TrackTokens) Verify(token string, gID, mID uuid.UUID) error {
	var claims trackClaims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return t.key, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithSubject(mID.String()),
		jwt.WithTimeFunc(t.now),
	)
	if err != nil {
		return fmt.Errorf("%w: %w", domain.ErrUnauthorized, err)
	}
	if claims.GroupID != gID.String() {
		return fmt.Errorf("%w: track token is for another group", domain.ErrUnauthorized)
	}
	return nil
}
