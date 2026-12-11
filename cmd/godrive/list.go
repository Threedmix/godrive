package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type listEntry struct {
	Name  string `json:"name"`
	IsDir bool   `json:"is_dir"`
	Size  int64  `json:"size"`
}

func list(client *http.Client, serverURL, remotePath string) ([]listEntry, error) {
	endpoint := strings.TrimRight(serverURL, "/") + "/list"

	if remotePath != "" {
		query := url.Values{}
		query.Set("path", remotePath)

		endpoint += "?" + query.Encode()
	}

	resp, err := client.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("list request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("list failed: %s", resp.Status)
	}

	var entries []listEntry

	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return nil, fmt.Errorf("decode directory entries: %w", err)
	}

	return entries, nil
}
