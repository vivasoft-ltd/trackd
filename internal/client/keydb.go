package client

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/vivasoft-ltd/trackd/config"

	"github.com/redis/go-redis/v9"
)

const keyDBPingTimeout = time.Second

func OpenKeyDB(ctx context.Context, cfg config.KeyDBConfig) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr: net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		DB:   cfg.DB,
		// without this go-redis ignores the request deadline
		ContextTimeoutEnabled: true,
	})

	ctx, cancel := context.WithTimeout(ctx, keyDBPingTimeout)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("ping keydb: %w", err)
	}
	return rdb, nil
}
