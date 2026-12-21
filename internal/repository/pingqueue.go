package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/redis/go-redis/v9"
)

const pingQueueKey = "ping-queue"

// push only while the list is below the limit
var enqueueScript = redis.NewScript(`
if redis.call("LLEN", KEYS[1]) >= tonumber(ARGV[2]) then
	return 0
end
redis.call("RPUSH", KEYS[1], ARGV[1])
return 1
`)

// pop up to n items and return them with the count left
var dequeueScript = redis.NewScript(`
local items = redis.call("LRANGE", KEYS[1], 0, tonumber(ARGV[1]) - 1)
redis.call("LTRIM", KEYS[1], #items, -1)
return {items, redis.call("LLEN", KEYS[1])}
`)

type PingQueue struct {
	rdb   redis.Cmdable
	limit int
}

func NewPingQueue(rdb redis.Cmdable, limit int) *PingQueue {
	return &PingQueue{rdb: rdb, limit: limit}
}

func (q *PingQueue) Enqueue(ctx context.Context, p domain.Ping) (bool, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return false, fmt.Errorf("encode ping: %w", err)
	}
	added, err := enqueueScript.Run(ctx, q.rdb, []string{pingQueueKey}, b, q.limit).Int()
	if err != nil {
		return false, fmt.Errorf("enqueue ping: %w", err)
	}
	return added == 1, nil
}

// bad entries are dropped so they cannot crash the writer
func (q *PingQueue) Dequeue(ctx context.Context, n int) ([]domain.Ping, int, error) {
	res, err := dequeueScript.Run(ctx, q.rdb, []string{pingQueueKey}, n).Slice()
	if err != nil {
		return nil, 0, fmt.Errorf("dequeue pings: %w", err)
	}
	items, remaining, err := parseDequeueReply(res)
	if err != nil {
		return nil, 0, err
	}
	return decodePings(items), remaining, nil
}

// ignores the limit so failed pings are not lost
func (q *PingQueue) Requeue(ctx context.Context, pings []domain.Ping) error {
	if len(pings) == 0 {
		return nil
	}
	vals := make([]any, 0, len(pings))
	for _, p := range pings {
		b, err := json.Marshal(p)
		if err != nil {
			return fmt.Errorf("encode ping: %w", err)
		}
		vals = append(vals, b)
	}
	if err := q.rdb.RPush(ctx, pingQueueKey, vals...).Err(); err != nil {
		return fmt.Errorf("requeue pings: %w", err)
	}
	return nil
}

func parseDequeueReply(res []any) ([]any, int, error) {
	if len(res) != 2 {
		return nil, 0, fmt.Errorf("dequeue pings: unexpected reply length %d", len(res))
	}
	items, ok := res[0].([]any)
	if !ok {
		return nil, 0, fmt.Errorf("dequeue pings: unexpected items type %T", res[0])
	}
	remaining, ok := res[1].(int64)
	if !ok {
		return nil, 0, fmt.Errorf("dequeue pings: unexpected length type %T", res[1])
	}
	return items, int(remaining), nil
}

func decodePings(items []any) []domain.Ping {
	pings := make([]domain.Ping, 0, len(items))
	for _, item := range items {
		s, ok := item.(string)
		if !ok {
			slog.Warn("dropping queued ping", "error", fmt.Sprintf("unexpected item type %T", item))
			continue
		}
		p, err := decodePing([]byte(s))
		if err != nil {
			slog.Warn("dropping queued ping", "error", err)
			continue
		}
		pings = append(pings, p)
	}
	return pings
}

func decodePing(b []byte) (domain.Ping, error) {
	var p domain.Ping
	if err := json.Unmarshal(b, &p); err != nil {
		return domain.Ping{}, fmt.Errorf("decode ping: %w", err)
	}
	if err := p.Validate(); err != nil {
		return domain.Ping{}, err
	}
	return p, nil
}
