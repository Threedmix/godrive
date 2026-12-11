package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
)

type moveRequest struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
}

func move(client *http.Client, serverURL, source, destination string) error {
	source = strings.TrimSuffix(source, "/")
	destination = strings.TrimSuffix(destination, "/")

	if source == "" || source == "." || !fs.ValidPath(source) {
		return fmt.Errorf("invalid source path: %q", source)
	}

	if destination == "" || destination == "." || !fs.ValidPath(destination) {
		return fmt.Errorf("invalid destination path: %q", destination)
	}

	data, err := json.Marshal(moveRequest{
		Source:      source,
		Destination: destination,
	})
	if err != nil {
		return fmt.Errorf("encode move request: %w", err)
	}

	endpoint := strings.TrimRight(serverURL, "/") + "/move"

	req, err := http.NewRequest(
		http.MethodPost,
		endpoint,
		bytes.NewReader(data),
	)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("move request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("move failed: %s", resp.Status)
	}

	return nil
}
