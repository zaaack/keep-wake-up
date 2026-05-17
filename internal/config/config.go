package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const (
	defaultIntervalMinutes = 10
	defaultPixelOffset     = 1
)

type Config struct {
	Enabled         bool `json:"enabled"`
	IntervalMinutes int  `json:"interval_minutes"`
	PixelOffset     int  `json:"pixel_offset"`
}

func Default() Config {
	return Config{
		Enabled:         true,
		IntervalMinutes: defaultIntervalMinutes,
		PixelOffset:     defaultPixelOffset,
	}
}

func (c Config) Normalize() Config {
	if c.IntervalMinutes <= 0 {
		c.IntervalMinutes = defaultIntervalMinutes
	}
	if c.PixelOffset <= 0 {
		c.PixelOffset = defaultPixelOffset
	}
	return c
}

func ConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "keep-wake-up", "config.json"), nil
}

func Load() (Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return Config{}, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Config{}, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}

	return cfg.Normalize(), nil
}

func Save(cfg Config) error {
	cfg = cfg.Normalize()

	path, err := ConfigPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
