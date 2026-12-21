package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const pingChannelPrefix = "ping-received:"

type PingBus struct {
	rdb *redis.Client
}

func NewPingBus(rdb *redis.Client) *PingBus {
	return &PingBus{rdb: rdb}
}

func (b *PingBus) Publish(ctx context.Context, p domain.Ping) error {
	msg, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("encode ping: %w", err)
	}
	if err := b.rdb.Publish(ctx, pingChannel(p.MemberID), msg).Err(); err != nil {
		return fmt.Errorf("publish ping: %w", err)
	}
	return nil
}

// the channel closes when ctx ends. go-redis reconnects by itself
func (b *PingBus) Subscribe(ctx context.Context) <-chan domain.Ping {
	sub := b.rdb.PSubscribe(ctx, pingChannelPrefix+"*")
	out := make(chan domain.Ping)

	go func() {
		defer close(out)
		defer func() { _ = sub.Close() }()

		msgs := sub.Channel()
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-msgs:
				if !ok {
					return
				}
				p, err := decodePing([]byte(msg.Payload))
				if err != nil {
					slog.Warn("dropping published ping", "channel", msg.Channel, "error", err)
					continue
				}
				select {
				case out <- p:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out
}

func pingChannel(memberID uuid.UUID) string {
	return pingChannelPrefix + memberID.String()
}
