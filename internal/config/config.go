package config

import (
	"fmt"

	"github.com/go-core-fx/config"
)

type (
	Config struct {
		HTTP HTTPConfig `koanf:"http"`
	}

	HTTPConfig struct {
		ListenAddress string   `koanf:"listen_addr"`
		ProxyHeader   string   `koanf:"proxy_header"`
		Proxies       []string `koanf:"proxies"`
	}
)

func New() (Config, error) {
	cfg := Config{
		HTTP: HTTPConfig{
			ListenAddress: "127.0.0.1:3000",
			ProxyHeader:   "X-Forwarded-For",
			Proxies:       []string{},
		},
	}

	if err := config.Load(&cfg); err != nil {
		return Config{}, fmt.Errorf("loading config: %w", err)
	}

	return cfg, nil
}
