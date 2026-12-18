package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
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

	case "upload", "download":
		command := os.Args[1]

		flags := flag.NewFlagSet(command, flag.ExitOnError)
		dir := flags.String("d", ".", "destination directory")
		flags.Parse(os.Args[2:])

		files := flags.Args()

		if len(files) == 0 || *dir == "" {
			fmt.Fprintf(os.Stderr,
				"Usage: godrive %s [-d directory] <file> [file...]\n",
				command)
			os.Exit(1)
		}

		client := &http.Client{}

		err := runTransfers(files, func(file string) error {
			if command == "upload" {
				remotePath := path.Join(*dir, filepath.Base(file))
				return upload(client, serverURL, file, remotePath)
			}

			return download(client, serverURL, file, *dir)
		})

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fmt.Println("Transfer completed successfully")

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
