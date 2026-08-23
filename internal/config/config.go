package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Address         string
	LeaseTTL        time.Duration
	MaxConcurrent   int
	RetryBase       time.Duration
	Environment     string
	ShutdownTimeout time.Duration
}

func Load() Config {
	c := Config{Address: ":8090", LeaseTTL: time.Minute, MaxConcurrent: 32, RetryBase: 100 * time.Millisecond, Environment: "development", ShutdownTimeout: 10 * time.Second}
	if v := os.Getenv("SAGA_ADDR"); v != "" {
		c.Address = v
	}
	if v := os.Getenv("SAGA_ENV"); v != "" {
		c.Environment = v
	}
	if v := os.Getenv("SAGA_LEASE_TTL"); v != "" {
		if n, e := strconv.Atoi(v); e == nil && n > 0 {
			c.LeaseTTL = time.Duration(n) * time.Second
		}
	}
	return c
}
func (c Config) Validate() error {
	if strings.TrimSpace(c.Address) == "" {
		return errors.New("address required")
	}
	if c.LeaseTTL <= 0 {
		return errors.New("lease ttl must be positive")
	}
	if c.MaxConcurrent < 1 {
		return errors.New("max concurrent must be positive")
	}
	return nil
}
func (c Config) IsProduction() bool { return c.Environment == "production" }
