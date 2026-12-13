package serverconfig

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	ListenAddr string `json:"listen_addr"`
	Port       int    `json:"port"`
	DataDir    string `json:"data_dir"`
}

func Default() Config {
	return Config{
		ListenAddr: "127.0.0.1",
		Port:       8080,
		DataDir:    "./data",
	}
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read server config: %w", err)
	}

	cfg := Default()

	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("decode server config: %w", err)
	}

	if err := Validate(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func Validate(cfg Config) error {
	if strings.TrimSpace(cfg.ListenAddr) == "" {
		return fmt.Errorf("listen address is empty")
	}

	if cfg.Port < 1 || cfg.Port > 65535 {
		return fmt.Errorf("invalid port: %d", cfg.Port)
	}

	if strings.TrimSpace(cfg.DataDir) == "" {
		return fmt.Errorf("data directory is empty")
	}

	return nil
}
