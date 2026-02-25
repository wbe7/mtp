package config

import (
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type (
	// Config represents the application configuration
	Config struct {
		App  `yaml:"app"`
		HTTP `yaml:"http"`
		PDF  `yaml:"pdf"`
		CORS `yaml:"cors"`
	}

	// App represents general application settings
	App struct {
		Name    string `env-required:"true" yaml:"name"    env:"APP_NAME"`
		Version string `env-required:"true" yaml:"version" env:"APP_VERSION"`
	}

	// HTTP represents HTTP server settings
	HTTP struct {
		Port string `env-default:"8080" yaml:"port" env:"HTTP_PORT"`
	}

	// PDF represents PDF generation settings
	PDF struct {
		Timeout    time.Duration `env-default:"30s" yaml:"timeout"     env:"PDF_TIMEOUT"`
		MaxWorkers int           `env-default:"5"   yaml:"max_workers" env:"PDF_MAX_WORKERS"`
	}

	// CORS represents CORS settings
	CORS struct {
		AllowedOrigins []string `yaml:"allowed_origins" env:"CORS_ALLOWED_ORIGINS" env-separator:","`
	}
)

// NewConfig returns a new Config instance by reading from .env and environment variables.
func NewConfig() (*Config, error) {
	cfg := &Config{}

	err := cleanenv.ReadConfig(".env", cfg)
	if err != nil {
		// If .env doesn't exist, we try to read from environment variables only
		err = cleanenv.ReadEnv(cfg)
		if err != nil {
			return nil, fmt.Errorf("config error: %w", err)
		}
	}

	return cfg, nil
}
