package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env         string
	HTTPPort    int
	BaseURL     string
	DatabaseURL string
	Workers     int

	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration
	DBConnMaxIdleTime time.Duration
	DBPingTimeout     time.Duration
}

// fff
func Load() (Config, error) {
	var cfg Config
	var err error

	cfg.Env = getEnvString("APP_ENV", "dev")

	cfg.HTTPPort, err = getEnvInt("HTTP_PORT", 8080)
	if err != nil {
		return Config{}, fmt.Errorf("HTTP_PORT: %w", err)
	}

	cfg.Workers, err = getEnvInt("WORKERS", 4)
	if err != nil {
		return Config{}, fmt.Errorf("WORKERS: %w", err)
	}
	if cfg.Workers < 1 {
		return Config{}, errors.New("WORKERS must be >= 1")
	}

	// BASE_URL: если не задан — собираем из порта
	cfg.BaseURL = os.Getenv("BASE_URL")
	if cfg.BaseURL == "" {
		cfg.BaseURL = fmt.Sprintf("http://localhost:%d", cfg.HTTPPort)
	}

	cfg.DatabaseURL = os.Getenv("DATABASE_URL")
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	cfg.DBMaxOpenConns, err = getEnvInt("DB_MAX_OPEN_CONNS", 10)
	if err != nil {
		return Config{}, fmt.Errorf("DB_MAX_OPEN_CONNS: %w", err)
	}
	cfg.DBMaxIdleConns, err = getEnvInt("DB_MAX_IDLE_CONNS", 10)
	if err != nil {
		return Config{}, fmt.Errorf("DB_MAX_IDLE_CONNS: %w", err)
	}

	cfg.DBConnMaxLifetime, err = getEnvDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute)
	if err != nil {
		return Config{}, fmt.Errorf("DB_CONN_MAX_LIFETIME: %w", err)
	}
	cfg.DBConnMaxIdleTime, err = getEnvDuration("DB_CONN_MAX_IDLE_TIME", 5*time.Minute)
	if err != nil {
		return Config{}, fmt.Errorf("DB_CONN_MAX_IDLE_TIME: %w", err)
	}
	cfg.DBPingTimeout, err = getEnvDuration("DB_PING_TIMEOUT", 3*time.Second)
	if err != nil {
		return Config{}, fmt.Errorf("DB_PING_TIMEOUT: %w", err)
	}

	// ---- validation & normalization ----
	if cfg.DBMaxOpenConns < 1 {
		return Config{}, errors.New("DB_MAX_OPEN_CONNS must be >= 1")
	}
	if cfg.DBMaxIdleConns < 0 {
		return Config{}, errors.New("DB_MAX_IDLE_CONNS must be >= 0")
	}
	if cfg.DBMaxIdleConns > cfg.DBMaxOpenConns {
		// нормализуем: idle не должен быть больше open
		cfg.DBMaxIdleConns = cfg.DBMaxOpenConns
	}

	if cfg.DBConnMaxLifetime < 0 {
		return Config{}, errors.New("DB_CONN_MAX_LIFETIME must be >= 0")
	}
	if cfg.DBConnMaxIdleTime < 0 {
		return Config{}, errors.New("DB_CONN_MAX_IDLE_TIME must be >= 0")
	}
	if cfg.DBPingTimeout <= 0 {
		return Config{}, errors.New("DB_PING_TIMEOUT must be > 0")
	}

	return cfg, nil
}

func getEnvString(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func getEnvInt(key string, def int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("must be int, got %q", v)
	}
	return n, nil
}

func getEnvDuration(key string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("must be duration (e.g. 3s, 1m), got %q", v)
	}
	return d, nil
}
