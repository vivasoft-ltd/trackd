package config

import (
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v2"
)

type Config struct {
	App          AppConfig        `yaml:"app"`
	DB           PostgresConfig   `yaml:"db"`
	NetworkCache KeyDBConfig      `yaml:"network_cache"`
	InMemCache   InMemCacheConfig `yaml:"in_mem_cache"`
}

type AppConfig struct {
	Port           int      `yaml:"port"`
	IPRateLimit    int      `yaml:"ip_rate_limit"`
	TrustedProxies []string `yaml:"trusted_proxies"`
	DBWriters      int      `yaml:"db_writers"`
	LogLevel       int      `yaml:"log_level"`
	AppKeyHeader   string   `yaml:"app_key_header"`
	AppKeyValue    string   `yaml:"app_key_value"`
	Mode           string   `yaml:"mode"`
	LogFile        string   `yaml:"log_file"`
	PingQueueLimit int      `yaml:"ping_queue_limit"`
	Timeouts       Timeouts `yaml:"timeouts"`
}

type Timeouts struct {
	ReadHeader time.Duration `yaml:"read_header"`
	Read       time.Duration `yaml:"read"`
	Write      time.Duration `yaml:"write"`
	Idle       time.Duration `yaml:"idle"`
	Request    time.Duration `yaml:"request"`
	Shutdown   time.Duration `yaml:"shutdown"`
}

type KeyDBConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	DB   int    `yaml:"db"`
}

type PostgresConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"db_name"`
	MaxOpen  int    `yaml:"max_open_conns"`
	MaxIdle  int    `yaml:"max_idle_conns"`
}

type InMemCacheConfig struct {
	Verbose            bool          `yaml:"verbose"`
	Shards             int           `yaml:"shards"` // must be a power of 2
	LifeWindow         time.Duration `yaml:"life_window"`
	CleanWindow        time.Duration `yaml:"clean_window"`
	MaxEntriesInWindow int           `yaml:"max_entries_in_window"`
	HardMaxCacheSize   int           `yaml:"hard_max_cache_size"`
}

func Load(path string) (Config, error) {
	b, err := os.ReadFile(path) //nolint:gosec // the operator chooses the config path
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}

	if v := os.Getenv(AppKeyEnv); v != "" {
		c.App.AppKeyValue = v
	}
	c.applyDefaults()
	return c, nil
}

func (c *Config) applyDefaults() {
	if c.App.AppKeyHeader == "" {
		c.App.AppKeyHeader = DefaultAppKeyHeader
	}
	if c.App.IPRateLimit == 0 {
		c.App.IPRateLimit = DefaultIPRateLimit
	}
	if c.App.DBWriters <= 0 {
		c.App.DBWriters = DefaultDBWriterCount
	}
	if c.App.PingQueueLimit <= 0 {
		c.App.PingQueueLimit = DefaultPingQueueLimit
	}

	if c.DB.MaxOpen <= 0 {
		c.DB.MaxOpen = DefaultDBMaxOpenConns
	}
	if c.DB.MaxIdle <= 0 {
		c.DB.MaxIdle = DefaultDBMaxIdleConns
	}

	t := &c.App.Timeouts
	setDefault(&t.ReadHeader, DefaultReadHeaderTimeout)
	setDefault(&t.Read, DefaultReadTimeout)
	setDefault(&t.Write, DefaultWriteTimeout)
	setDefault(&t.Idle, DefaultIdleTimeout)
	setDefault(&t.Request, DefaultRequestTimeout)
	setDefault(&t.Shutdown, DefaultShutdownTimeout)
}

func setDefault(d *time.Duration, def time.Duration) {
	if *d <= 0 {
		*d = def
	}
}

func (c Config) Validate() error {
	if err := c.App.Validate(); err != nil {
		return err
	}
	if c.DB.MaxOpen <= c.App.DBWriters {
		// writers hold a connection each, requests need the rest
		return fmt.Errorf("db.max_open_conns (%d) must be more than app.db_writers (%d)", c.DB.MaxOpen, c.App.DBWriters)
	}
	return nil
}

func (a AppConfig) Validate() error {
	if len(a.AppKeyValue) < MinAppKeyLength {
		return fmt.Errorf("app key must be at least %d characters, set it with the %s environment variable", MinAppKeyLength, AppKeyEnv)
	}
	if a.Timeouts.Request >= a.Timeouts.Write {
		// past the write timeout the server cannot send the timeout response
		return fmt.Errorf("timeouts.request (%s) must be shorter than timeouts.write (%s)", a.Timeouts.Request, a.Timeouts.Write)
	}
	if _, err := a.TrustedProxyRanges(); err != nil {
		return err
	}
	return nil
}

// TrustedProxyRanges parses the CIDRs of proxies whose X-Forwarded-For header is trusted.
func (a AppConfig) TrustedProxyRanges() ([]*net.IPNet, error) {
	ranges := make([]*net.IPNet, 0, len(a.TrustedProxies))
	for _, raw := range a.TrustedProxies {
		_, ipNet, err := net.ParseCIDR(strings.TrimSpace(raw))
		if err != nil {
			return nil, fmt.Errorf("trusted_proxies: %q is not a valid CIDR", raw)
		}
		ranges = append(ranges, ipNet)
	}
	return ranges, nil
}

func (p PostgresConfig) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(p.User, p.Password),
		Host:     net.JoinHostPort(p.Host, strconv.Itoa(p.Port)),
		Path:     "/" + p.DBName,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}

func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Any("app", c.App),
		slog.Any("db", c.DB),
		slog.Any("network_cache", c.NetworkCache),
		slog.Any("in_mem_cache", c.InMemCache),
	)
}

func (a AppConfig) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Int("port", a.Port),
		slog.Int("ip_rate_limit", a.IPRateLimit),
		slog.Any("trusted_proxies", a.TrustedProxies),
		slog.Int("db_writers", a.DBWriters),
		slog.Int("log_level", a.LogLevel),
		slog.String("app_key_header", a.AppKeyHeader),
		slog.String("app_key_value", redacted),
		slog.String("mode", a.Mode),
		slog.String("log_file", a.LogFile),
		slog.Int("ping_queue_limit", a.PingQueueLimit),
		slog.Any("timeouts", a.Timeouts),
	)
}

func (t Timeouts) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("read_header", t.ReadHeader.String()),
		slog.String("read", t.Read.String()),
		slog.String("write", t.Write.String()),
		slog.String("idle", t.Idle.String()),
		slog.String("request", t.Request.String()),
		slog.String("shutdown", t.Shutdown.String()),
	)
}

func (p PostgresConfig) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("host", p.Host),
		slog.Int("port", p.Port),
		slog.String("user", p.User),
		slog.String("password", redacted),
		slog.String("db_name", p.DBName),
		slog.Int("max_open_conns", p.MaxOpen),
		slog.Int("max_idle_conns", p.MaxIdle),
	)
}
