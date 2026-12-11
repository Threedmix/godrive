package main

import (
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
)

func mkdir(client *http.Client, serverURL, remotePath string) error {
	remotePath = strings.TrimSuffix(remotePath, "/")

	if remotePath == "" || remotePath == "." || !fs.ValidPath(remotePath) {
		return fmt.Errorf("invalid directory path: %q", remotePath)
	}

	u := url.URL{
		Path: "/directories/" + remotePath,
	}

	endpoint := strings.TrimRight(serverURL, "/") + u.EscapedPath()

	req, err := http.NewRequest(http.MethodPut, endpoint, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("mkdir request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("mkdir failed: %s", resp.Status)
	}

	return nil
}
