package main

import (
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func upload(client *http.Client, serverURL, localPath, remotePath string) error {
	file, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("get file info: %w", err)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file: %s", localPath)
	}

	if remotePath == "" {
		remotePath = filepath.Base(localPath)
	}

	if remotePath == "." || !fs.ValidPath(remotePath) {
		return fmt.Errorf("invalid remote path: %q", remotePath)
	}

	u := url.URL{
		Path: "/files/" + remotePath,
	}

	endpoint := strings.TrimRight(serverURL, "/") + u.EscapedPath()

	req, err := http.NewRequest(http.MethodPut, endpoint, file)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/octet-stream")
	req.ContentLength = info.Size()

	if info.Size() == 0 {
		req.Body = http.NoBody
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("upload request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent &&
		resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("upload failed: %s", resp.Status)
	}

	return nil
}
