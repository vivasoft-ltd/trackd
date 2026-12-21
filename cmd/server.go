package cmd

import (
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vivasoft-ltd/trackd/config"
	"github.com/vivasoft-ltd/trackd/internal/client"
	"github.com/vivasoft-ltd/trackd/internal/repository"
	"github.com/vivasoft-ltd/trackd/internal/server"
	"github.com/vivasoft-ltd/trackd/internal/service"
	"github.com/vivasoft-ltd/trackd/internal/worker"

	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"
)

const pingWriteInterval = time.Second

func NewServeCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start Server",
		Args:  cobra.NoArgs,
		RunE:  runServe,
	}
}

func runServe(cmd *cobra.Command, _ []string) error {
	cfg, err := config.Load(os.Getenv(config.ConfigEnv))
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return err
	}

	logger, closeLog := newLogger(cfg.App)
	defer closeLog()
	slog.SetDefault(logger)
	slog.Info("config loaded", "config", cfg)

	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := client.OpenPostgres(ctx, cfg.DB, cfg.App.Mode != config.AppModeProd)
	if err != nil {
		return err
	}
	defer db.Close()

	rdb, err := client.OpenKeyDB(ctx, cfg.NetworkCache)
	if err != nil {
		return err
	}
	defer rdb.Close()

	memberCache, err := repository.NewMemberCache(ctx, cfg.InMemCache)
	if err != nil {
		return err
	}
	defer memberCache.Close()

	entityRepo := repository.NewEntityRepo(db)
	pingRepo := repository.NewPingRepo(db)
	pingQueue := repository.NewPingQueue(rdb, cfg.App.PingQueueLimit)
	pingBus := repository.NewPingBus(rdb)

	entities := service.NewEntityService(entityRepo, memberCache)
	pings := service.NewPingService(entities, pingRepo, pingQueue, pingBus)
	tracker := service.NewTracker()
	writer := worker.NewPingWriter(pingQueue, pingRepo, cfg.App.DBWriters, pingWriteInterval)
	srv, err := server.New(cfg.App, entities, pings, tracker)
	if err != nil {
		return fmt.Errorf("create server: %w", err)
	}

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { writer.Run(ctx); return nil })
	g.Go(func() error { tracker.Run(ctx, pingBus.Subscribe(ctx)); return nil })

	if err := g.Wait(); err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}
