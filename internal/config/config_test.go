package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMissingConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Server != "http://127.0.0.1:8080" {
		t.Errorf("unexpected default server: %s", cfg.Server)
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "godrive", "config.json")

	expected := Config{
		Server: "http://192.168.1.100:8080",
	}

	if err := Save(path, expected); err != nil {
		t.Fatal(err)
	}

	actual, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if actual.Server != expected.Server {
		t.Errorf(
			"expected server %q, got %q",
			expected.Server,
			actual.Server,
		)
	}
}

func TestLoadInvalidConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	if err := os.WriteFile(path, []byte("{invalid json"), 0600); err != nil {
		t.Fatal(err)
	}

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestSaveInvalidServer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	cfg := Config{
		Server: "invalid-address",
	}

	if err := Save(path, cfg); err == nil {
		t.Fatal("expected error for invalid server URL")
	}
}
