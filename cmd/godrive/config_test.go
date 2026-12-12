package main

import (
	"path/filepath"
	"testing"

	appconfig "github.com/Threedmix/godrive/internal/config"
)

func TestSetConfigServer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	expected := "http://192.168.1.100:8080"

	if err := setConfig(path, "server", expected); err != nil {
		t.Fatal(err)
	}

	cfg, err := appconfig.Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Server != expected {
		t.Errorf("expected %q, got %q", expected, cfg.Server)
	}
}

func TestSetConfigInvalidServer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	err := setConfig(path, "server", "invalid-address")
	if err == nil {
		t.Fatal("expected error for invalid server URL")
	}
}

func TestSetConfigUnknownKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	err := setConfig(path, "port", "8080")
	if err == nil {
		t.Fatal("expected error for unknown config key")
	}
}
