package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	appconfig "github.com/Threedmix/godrive/internal/config"
)

func ping(client *http.Client, serverURL string) error {
	resp, err := client.Get(serverURL + "/health")
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}

	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: godrive <command>")
		os.Exit(1)
	}

	configPath, err := appconfig.Path()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if os.Args[1] == "config" {
		if err := runConfigCommand(configPath, os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	cfg, err := appconfig.Load(configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	serverURL := cfg.Server

	switch os.Args[1] {
	case "ping":
		client := &http.Client{
			Timeout: 5 * time.Second,
		}

		if err := ping(client, serverURL); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fmt.Println("GoDrive server is available")

	case "upload":
		if len(os.Args) < 3 || len(os.Args) > 4 {
			fmt.Fprintln(os.Stderr,
				"Usage: godrive upload <file> [remote-path]")
			os.Exit(1)
		}

		localPath := os.Args[2]
		remotePath := ""

		if len(os.Args) == 4 {
			remotePath = os.Args[3]
		}

		client := &http.Client{}

		if err := upload(client, serverURL, localPath, remotePath); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fmt.Println("File uploaded successfully")

	case "download":
		if len(os.Args) < 3 || len(os.Args) > 4 {
			fmt.Fprintln(os.Stderr,
				"Usage: godrive download <file> [directory]")
			os.Exit(1)
		}

		name := os.Args[2]
		destDir := "."

		if len(os.Args) == 4 {
			destDir = os.Args[3]
		}

		client := &http.Client{}

		if err := download(client, serverURL, name, destDir); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fmt.Println("File downloaded successfully")

	case "ls":
		if len(os.Args) > 3 {
			fmt.Fprintln(os.Stderr,
				"Usage: godrive ls [remote-path]")
			os.Exit(1)
		}

		remotePath := ""

		if len(os.Args) == 3 {
			remotePath = os.Args[2]
		}

		client := &http.Client{
			Timeout: 5 * time.Second,
		}

		entries, err := list(client, serverURL, remotePath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		for _, entry := range entries {
			if entry.IsDir {
				fmt.Printf("DIR\t%s/\n", entry.Name)
			} else {
				fmt.Printf("FILE\t%s\t%d B\n", entry.Name, entry.Size)
			}
		}

	case "mkdir":
		if len(os.Args) != 3 {
			fmt.Fprintln(os.Stderr,
				"Usage: godrive mkdir <remote-path>")
			os.Exit(1)
		}

		client := &http.Client{
			Timeout: 5 * time.Second,
		}

		if err := mkdir(client, serverURL, os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fmt.Println("Directory created successfully")

	case "rm":
		if len(os.Args) != 3 {
			fmt.Fprintln(os.Stderr,
				"Usage: godrive rm <remote-path>")
			os.Exit(1)
		}

		client := &http.Client{
			Timeout: 5 * time.Second,
		}

		if err := remove(client, serverURL, os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fmt.Println("Removed successfully")

	case "mv":
		if len(os.Args) != 4 {
			fmt.Fprintln(os.Stderr,
				"Usage: godrive mv <source> <destination>")
			os.Exit(1)
		}

		client := &http.Client{
			Timeout: 5 * time.Second,
		}

		if err := move(client, serverURL, os.Args[2], os.Args[3]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fmt.Println("Moved successfully")

	default:
		fmt.Fprintln(os.Stderr, "Unknown command:", os.Args[1])
		os.Exit(1)
	}
}
