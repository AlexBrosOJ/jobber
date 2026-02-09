package config

import (
	"fmt"
	"os"
)

type Config struct {
	HTTP HTTPConfig
}

type HTTPConfig struct {
	Port string
}

func Load() (*Config, error) {
	port := os.Getenv("HTTP_PORT")
	if port == "" {
		return nil, fmt.Errorf("HTTP_PORT is not set")
	}

	cfg := &Config{
		HTTP: HTTPConfig{
			Port: port,
		},
	}

	return cfg, nil
}
