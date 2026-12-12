package main

import (
	"fmt"

	appconfig "github.com/Threedmix/godrive/internal/config"
)

func runConfigCommand(configPath string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("Usage: godrive config <show|set>")
	}

	switch args[0] {
	case "show":
		if len(args) != 1 {
			return fmt.Errorf("Usage: godrive config show")
		}

		return showConfig(configPath)

	case "set":
		if len(args) != 3 {
			return fmt.Errorf("Usage: godrive config set <key> <value>")
		}

		return setConfig(configPath, args[1], args[2])

	default:
		return fmt.Errorf("unknown config command: %s", args[0])
	}
}

func showConfig(configPath string) error {
	cfg, err := appconfig.Load(configPath)
	if err != nil {
		return err
	}

	fmt.Printf("Config file: %s\n", configPath)
	fmt.Printf("Server: %s\n", cfg.Server)

	return nil
}

func setConfig(configPath, key, value string) error {
	cfg, err := appconfig.Load(configPath)
	if err != nil {
		return err
	}

	switch key {
	case "server":
		cfg.Server = value
	default:
		return fmt.Errorf("unknown config key: %s", key)
	}

	if err := appconfig.Save(configPath, cfg); err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	return nil
}
