package serverconfig

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()

	if cfg.ListenAddr != "127.0.0.1" {
		t.Errorf("unexpected listen address: %s", cfg.ListenAddr)
	}

	if cfg.Port != 8080 {
		t.Errorf("unexpected port: %d", cfg.Port)
	}

	if cfg.DataDir != "./data" {
		t.Errorf("unexpected data directory: %s", cfg.DataDir)
	}
}

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.json")

	data := []byte(`{
		"listen_addr": "0.0.0.0",
		"port": 9000,
		"data_dir": "/var/lib/godrive"
	}`)

	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.ListenAddr != "0.0.0.0" {
		t.Errorf("unexpected listen address: %s", cfg.ListenAddr)
	}

	if cfg.Port != 9000 {
		t.Errorf("unexpected port: %d", cfg.Port)
	}

	if cfg.DataDir != "/var/lib/godrive" {
		t.Errorf("unexpected data directory: %s", cfg.DataDir)
	}
}

func TestLoadUsesDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.json")

	if err := os.WriteFile(path, []byte(`{"port": 9000}`), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.ListenAddr != "127.0.0.1" {
		t.Errorf("unexpected listen address: %s", cfg.ListenAddr)
	}

	if cfg.Port != 9000 {
		t.Errorf("unexpected port: %d", cfg.Port)
	}

	if cfg.DataDir != "./data" {
		t.Errorf("unexpected data directory: %s", cfg.DataDir)
	}
}

func TestValidateInvalidConfig(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
	}{
		{
			name: "empty address",
			cfg: Config{
				ListenAddr: "",
				Port:       8080,
				DataDir:    "./data",
			},
		},
		{
			name: "invalid port",
			cfg: Config{
				ListenAddr: "127.0.0.1",
				Port:       70000,
				DataDir:    "./data",
			},
		},
		{
			name: "empty data directory",
			cfg: Config{
				ListenAddr: "127.0.0.1",
				Port:       8080,
				DataDir:    "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Validate(tt.cfg); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
