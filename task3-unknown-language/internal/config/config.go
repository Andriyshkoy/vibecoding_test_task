// Package config provides environment-based application configuration parsing.
package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	Environment       string         `env:"APP_ENV" envDefault:"development"`
	EncryptionKey     string         `env:"ENCRYPTION_KEY,required"`
	InitialAdminToken string         `env:"INITIAL_ADMIN_TOKEN"`
	Server            ServerConfig   `envPrefix:"SERVER_"`
	Database          DatabaseConfig `envPrefix:"DB_"`
	Metrics           MetricsConfig  `envPrefix:"METRICS_"`
	Security          SecurityConfig `envPrefix:"SECURITY_"`
}

// ServerConfig controls HTTP server settings.
type ServerConfig struct {
	Host            string        `env:"HOST" envDefault:"0.0.0.0"`
	Port            int           `env:"PORT" envDefault:"8080"`
	ReadTimeout     time.Duration `env:"READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout    time.Duration `env:"WRITE_TIMEOUT" envDefault:"10s"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"15s"`
	MaxBodyBytes    int64         `env:"MAX_BODY_BYTES" envDefault:"1048576"`
}

// DatabaseConfig manages SQLite configuration.
type DatabaseConfig struct {
	Path            string        `env:"PATH" envDefault:"./data/vault.db"`
	RunMigrations   bool          `env:"RUN_MIGRATIONS" envDefault:"true"`
	MaxOpenConns    int           `env:"MAX_OPEN_CONNS" envDefault:"1"`
	MaxIdleConns    int           `env:"MAX_IDLE_CONNS" envDefault:"1"`
	ConnMaxLifetime time.Duration `env:"CONN_MAX_LIFETIME" envDefault:"1h"`
	BusyTimeout     time.Duration `env:"BUSY_TIMEOUT" envDefault:"5s"`
}

// MetricsConfig toggles Prometheus metrics exposure.
type MetricsConfig struct {
	Enabled bool   `env:"ENABLED" envDefault:"true"`
	Path    string `env:"PATH" envDefault:"/metrics"`
}

// SecurityConfig groups auth and rate limit settings.
type SecurityConfig struct {
	RequestIDHeader string        `env:"REQUEST_ID_HEADER" envDefault:"X-Request-ID"`
	RateLimitPerMin int           `env:"RATE_LIMIT_PER_MIN" envDefault:"120"`
	RevealAuditTTL  time.Duration `env:"REVEAL_AUDIT_TTL" envDefault:"720h"`
}

// Load reads configuration from .env (optional) and environment variables.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// MustLoad loads Config or panics.
func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic(err)
	}
	return cfg
}

// Validate performs basic sanity checks.
func (c *Config) Validate() error {
	if len(c.EncryptionKey) != 32 && len(c.EncryptionKey) != 16 {
		return fmt.Errorf("invalid ENCRYPTION_KEY length: want 16 or 32 bytes")
	}
	return nil
}

// Addr returns the listen address for the HTTP server.
func (c *Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}
