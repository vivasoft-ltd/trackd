package client

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/vivasoft-ltd/trackd/config"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/extra/bundebug"
)

const (
	dbConnectTimeout  = 5 * time.Second
	dbMaxConnLifetime = time.Hour
	dbMaxConnIdleTime = 30 * time.Minute
)

func OpenPostgres(ctx context.Context, cfg config.PostgresConfig, debug bool) (*bun.DB, error) {
	connCfg, err := pgx.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse postgres config: %w", err)
	}
	connCfg.ConnectTimeout = dbConnectTimeout
	connCfg.RuntimeParams["application_name"] = "trackd"
	connCfg.RuntimeParams["timezone"] = "UTC"
	connCfg.RuntimeParams["statement_timeout"] = "30s"
	connCfg.RuntimeParams["idle_in_transaction_session_timeout"] = "5min"

	sqldb := stdlib.OpenDB(*connCfg)
	sqldb.SetMaxOpenConns(cfg.MaxOpen)
	sqldb.SetMaxIdleConns(cfg.MaxIdle)
	sqldb.SetConnMaxLifetime(dbMaxConnLifetime)
	sqldb.SetConnMaxIdleTime(dbMaxConnIdleTime)

	if err := ping(ctx, sqldb); err != nil {
		_ = sqldb.Close()
		return nil, err
	}

	db := bun.NewDB(sqldb, pgdialect.New())
	if debug {
		db.AddQueryHook(bundebug.NewQueryHook(
			bundebug.WithVerbose(true),
			bundebug.FromEnv("BUNDEBUG"),
		))
	}
	return db, nil
}

func ping(ctx context.Context, db *sql.DB) error {
	ctx, cancel := context.WithTimeout(ctx, dbConnectTimeout)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
	}
	return nil
}
