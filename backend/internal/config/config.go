package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
)

type Config struct {
	AppAddr     string
	DatabaseURL string
}

// Load membaca konfigurasi sekali saat mulai dan menolak nilai yang salah.
func Load() (Config, error) {
	cfg := Config{
		AppAddr:     strings.TrimSpace(os.Getenv("APP_ADDR")),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
	}

	var errs []error
	if cfg.AppAddr == "" {
		errs = append(errs, errors.New("APP_ADDR is required"))
	} else if _, _, err := net.SplitHostPort(cfg.AppAddr); err != nil {
		errs = append(errs, fmt.Errorf("APP_ADDR must look like :8080: %w", err))
	}
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}
