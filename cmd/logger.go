package cmd

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/vivasoft-ltd/trackd/config"
)

func newLogger(cfg config.AppConfig) (*slog.Logger, func()) {
	opts := &slog.HandlerOptions{
		AddSource: cfg.Mode != config.AppModeProd,
		Level:     slog.Level(cfg.LogLevel),
	}

	var w io.Writer = os.Stdout
	closeFn := func() {}
	if cfg.LogFile != "" {
		f, err := os.OpenFile(cfg.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			slog.Warn("cannot open log file, logging to stdout only", "file", cfg.LogFile, "error", err)
		} else {
			w = io.MultiWriter(os.Stdout, f)
			closeFn = func() { _ = f.Close() }
		}
	}
	return slog.New(slog.NewJSONHandler(w, opts)), closeFn
}

// goose logs through this so migrate output is json too
type gooseLogger struct{ l *slog.Logger }

func (g gooseLogger) Printf(format string, v ...any) {
	g.l.Info(strings.TrimSpace(fmt.Sprintf(format, v...)))
}

func (g gooseLogger) Fatalf(format string, v ...any) {
	g.l.Error(strings.TrimSpace(fmt.Sprintf(format, v...)))
	os.Exit(1)
}
