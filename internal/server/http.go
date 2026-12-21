package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/vivasoft-ltd/trackd/config"
	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"
)

type EntityService interface {
	CreateGroup(ctx context.Context, metadata map[string]any) (domain.Group, error)
	UpdateGroup(ctx context.Context, g domain.Group) (domain.Group, error)
	DeleteGroup(ctx context.Context, id uuid.UUID) error
	GroupInfo(ctx context.Context, id uuid.UUID, p domain.EntityPagination) (domain.GroupInfo, error)

	AddMember(ctx context.Context, groupID uuid.UUID, metadata map[string]any) (domain.Member, error)
	UpdateMember(ctx context.Context, groupID, id uuid.UUID, metadata map[string]any) error
	RemoveMember(ctx context.Context, groupID, id uuid.UUID) error
	Member(ctx context.Context, groupID, id uuid.UUID) (domain.Member, error)
}

type PingService interface {
	RegisterPing(ctx context.Context, p domain.Ping) (domain.Ping, error)
	MemberPings(ctx context.Context, mp domain.MemberPings) (domain.MemberPings, error)
	GroupPings(ctx context.Context, gp domain.GroupPings) (domain.GroupPings, error)
}

type Tracker interface {
	Subscribe(memberID uuid.UUID) (<-chan domain.Ping, func())
}

type Server struct {
	echo *echo.Echo
	http *http.Server

	entities EntityService
	pings    PingService
	tracker  Tracker
	tokens   TrackTokens
	timeouts config.Timeouts

	appKeyHeader string
	appKey       string
}

func New(cfg config.AppConfig, entities EntityService, pings PingService, tracker Tracker) (*Server, error) {
	extractor, err := newIPExtractor(cfg)
	if err != nil {
		return nil, err
	}

	e := echo.New()
	e.HideBanner = true
	e.IPExtractor = extractor

	s := &Server{
		echo: e,
		http: &http.Server{
			Addr:              ":" + strconv.Itoa(cfg.Port),
			Handler:           e,
			ReadHeaderTimeout: cfg.Timeouts.ReadHeader,
			ReadTimeout:       cfg.Timeouts.Read,
			WriteTimeout:      cfg.Timeouts.Write,
			IdleTimeout:       cfg.Timeouts.Idle,
		},
		entities:     entities,
		pings:        pings,
		tracker:      tracker,
		tokens:       NewTrackTokens(cfg.AppKeyValue, trackTokenTTL),
		timeouts:     cfg.Timeouts,
		appKeyHeader: cfg.AppKeyHeader,
		appKey:       cfg.AppKeyValue,
	}

	// slog request log. The path is logged without the query, which can hold a track token.
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod:    true,
		LogURIPath:   true,
		LogRoutePath: true,
		LogStatus:    true,
		LogLatency:   true,
		LogRemoteIP:  true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			slog.InfoContext(c.Request().Context(), "request",
				"method", v.Method, "path", v.URIPath, "route", v.RoutePath,
				"status", v.Status, "latency", v.Latency, "remote_ip", v.RemoteIP)
			return nil
		},
	}))
	e.Use(middleware.BodyLimit("1M"))
	if cfg.IPRateLimit > 0 {
		e.Use(middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(rate.Limit(cfg.IPRateLimit))))
	}
	if cfg.Timeouts.Request > 0 {
		// the deadline reaches postgres and keydb through the request context
		e.Use(middleware.ContextTimeout(cfg.Timeouts.Request))
	}
	e.Use(s.authenticate)
	s.routes()
	return s, nil
}

// X-Forwarded-For is only read when the direct peer is a configured proxy.
func newIPExtractor(cfg config.AppConfig) (echo.IPExtractor, error) {
	ranges, err := cfg.TrustedProxyRanges()
	if err != nil {
		return nil, err
	}
	if len(ranges) == 0 {
		return echo.ExtractIPDirect(), nil
	}
	options := []echo.TrustOption{
		echo.TrustLoopback(false),
		echo.TrustLinkLocal(false),
		echo.TrustPrivateNet(false),
	}
	for _, r := range ranges {
		options = append(options, echo.TrustIPRange(r))
	}
	return echo.ExtractIPFromXFFHeader(options...), nil
}

func (s *Server) Handler() http.Handler {
	return s.echo
}

func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() { errCh <- s.http.ListenAndServe() }()
	slog.Info("http server started", "addr", s.http.Addr)

	select {
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.timeouts.Shutdown)
	defer cancel()
	if err := s.http.Shutdown(ctx); err != nil {
		return fmt.Errorf("shut down http server: %w", err)
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server: %w", err)
	}
	slog.Info("http server stopped")
	return nil
}
