package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func download(client *http.Client, serverURL, name, destDir string) error {
	if name == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, "/\x00") {
		return fmt.Errorf("invalid file name: %q", name)
	}

	endpoint := serverURL + "/files/" + url.PathEscape(name)

	resp, err := client.Get(endpoint)
	if err != nil {
		return fmt.Errorf("download request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: %s", resp.Status)
	}

	destPath := filepath.Join(destDir, name)

	file, err := os.CreateTemp(destDir, ".download-*")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}

	defer func() {
		file.Close()
		os.Remove(file.Name())
	}()

	written, err := io.Copy(file, resp.Body)
	if err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	if resp.ContentLength >= 0 && written != resp.ContentLength {
		return fmt.Errorf(
			"incomplete download: expected %d bytes, got %d",
			resp.ContentLength, written,
		)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close file: %w", err)
	}

	if err := os.Rename(file.Name(), destPath); err != nil {
		return fmt.Errorf("rename file: %w", err)
	}

	return nil
}
