package config

import "time"

const (
	ConfigEnv = "APP_CONFIG"
	AppKeyEnv = "APP_KEY"
)

const (
	AppModeDev  = "DEV"
	AppModeProd = "PROD"
)

const (
	DefaultAppKeyHeader   = "AppKey"
	DefaultDBWriterCount  = 3
	DefaultPingQueueLimit = 1_000_000
	DefaultDBMaxOpenConns = 10
	DefaultDBMaxIdleConns = 2
	DefaultIPRateLimit    = 100 // requests per second per client IP
	MinAppKeyLength       = 32
)

const (
	DefaultReadHeaderTimeout = 5 * time.Second
	DefaultReadTimeout       = 15 * time.Second
	DefaultWriteTimeout      = 30 * time.Second
	DefaultIdleTimeout       = 2 * time.Minute
	DefaultRequestTimeout    = 20 * time.Second
	DefaultShutdownTimeout   = 15 * time.Second
)

const redacted = "[REDACTED]"
