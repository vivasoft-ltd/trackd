package config

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	t.Setenv(AppKeyEnv, "from-env")
	path := writeConfig(t, "app:\n  app_key_value: from-file\n  app_key_header: X-Key\nin_mem_cache:\n  life_window: 10m\n")

	c, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	want := AppConfig{
		AppKeyValue:    "from-env",
		AppKeyHeader:   "X-Key",
		IPRateLimit:    DefaultIPRateLimit,
		DBWriters:      DefaultDBWriterCount,
		PingQueueLimit: DefaultPingQueueLimit,
		Timeouts: Timeouts{
			ReadHeader: DefaultReadHeaderTimeout,
			Read:       DefaultReadTimeout,
			Write:      DefaultWriteTimeout,
			Idle:       DefaultIdleTimeout,
			Request:    DefaultRequestTimeout,
			Shutdown:   DefaultShutdownTimeout,
		},
	}
	if !reflect.DeepEqual(c.App, want) {
		t.Errorf("App = %+v, want %+v", c.App, want)
	}
	if c.DB.MaxOpen != DefaultDBMaxOpenConns || c.DB.MaxIdle != DefaultDBMaxIdleConns {
		t.Errorf("pool = %d open, %d idle; want defaults", c.DB.MaxOpen, c.DB.MaxIdle)
	}
	if c.InMemCache.LifeWindow != 10*time.Minute {
		t.Errorf("LifeWindow = %v, want 10m", c.InMemCache.LifeWindow)
	}
}

func TestLoad_errors(t *testing.T) {
	t.Parallel()

	for name, path := range map[string]string{
		"missing file": filepath.Join(t.TempDir(), "nope.yaml"),
		"invalid yaml": writeConfig(t, "app: ["),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := Load(path); err == nil {
				t.Fatal("Load succeeded, want error")
			}
		})
	}
}

func TestConfig_Validate(t *testing.T) {
	t.Parallel()

	valid := func() Config {
		return Config{
			App: AppConfig{
				AppKeyValue: strings.Repeat("k", MinAppKeyLength),
				DBWriters:   2,
				Timeouts:    Timeouts{Request: time.Second, Write: 2 * time.Second},
			},
			DB: PostgresConfig{MaxOpen: 3},
		}
	}
	tests := []struct {
		name    string
		change  func(*Config)
		wantErr bool
	}{
		{name: "valid", change: func(*Config) {}},
		{name: "short app key", change: func(c *Config) { c.App.AppKeyValue = "short" }, wantErr: true},
		{name: "request not shorter than write", change: func(c *Config) { c.App.Timeouts.Request = c.App.Timeouts.Write }, wantErr: true},
		{name: "writers use every connection", change: func(c *Config) { c.DB.MaxOpen = c.App.DBWriters }, wantErr: true},
		{name: "invalid trusted proxy", change: func(c *Config) { c.App.TrustedProxies = []string{"not-a-cidr"} }, wantErr: true},
		{name: "valid trusted proxy", change: func(c *Config) { c.App.TrustedProxies = []string{"10.0.0.0/8", "::1/128"} }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := valid()
			tc.change(&c)
			if err := c.Validate(); tc.wantErr != (err != nil) {
				t.Errorf("Validate() = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestPostgresConfig_DSN(t *testing.T) {
	t.Parallel()

	p := PostgresConfig{Host: "db", Port: 5432, User: "lt user", Password: "p@ss:w/rd", DBName: "trackd"}
	want := "postgres://lt%20user:p%40ss%3Aw%2Frd@db:5432/trackd?sslmode=disable"
	if got := p.DSN(); got != want {
		t.Errorf("DSN() = %q, want %q", got, want)
	}
}

func TestConfig_LogValue(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	c := Config{App: AppConfig{AppKeyValue: "app-secret"}, DB: PostgresConfig{Host: "db-host", Password: "db-secret"}}
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("config", "config", c)

	got := buf.String()
	if strings.Contains(got, "app-secret") || strings.Contains(got, "db-secret") {
		t.Errorf("secret in log output: %s", got)
	}
	if !strings.Contains(got, "db-host") {
		t.Errorf("host missing from log output: %s", got)
	}
}
