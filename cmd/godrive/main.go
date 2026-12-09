package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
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

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	serverURL := "http://127.0.0.1:8080"

	switch os.Args[1] {
	case "ping":
		if err := ping(client, serverURL); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fmt.Println("GoDrive server is available")

	default:
		fmt.Fprintln(os.Stderr, "Unknown command:", os.Args[1])
		os.Exit(1)
	}
}
