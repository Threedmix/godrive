package main

import (
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"strings"
)

func remove(client *http.Client, serverURL, remotePath string) error {
	remotePath = strings.TrimSuffix(remotePath, "/")

	if remotePath == "" ||
		remotePath == "." ||
		!fs.ValidPath(remotePath) ||
		strings.HasPrefix(path.Base(remotePath), ".upload-") {
		return fmt.Errorf("invalid file path: %q", remotePath)
	}

	u := url.URL{
		Path: "/files/" + remotePath,
	}

	endpoint := strings.TrimRight(serverURL, "/") + u.EscapedPath()

	req, err := http.NewRequest(http.MethodDelete, endpoint, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("remove request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("remove failed: %s", resp.Status)
	}

	return nil
}
