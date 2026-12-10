package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Threedmix/godrive/internal/storage"
)

func TestFileTransferIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	// Create server storage.
	root := t.TempDir()

	store, err := storage.New(root)
	if err != nil {
		t.Fatal(err)
	}

	// Start HTTP server.
	server := httptest.NewServer(newMux(store))
	defer server.Close()

	// Build the real CLI client.
	binary := filepath.Join(t.TempDir(), "godrive")

	build := exec.Command(
		"go", "build", "-o", binary, "../godrive",
	)

	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build client: %v\n%s", err, output)
	}

	// Create a local file.
	sourceDir := t.TempDir()
	destDir := t.TempDir()

	name := "Тестовый файл #1.bin"
	content := []byte{0, 1, 2, 3, 10, 128, 255}

	sourcePath := filepath.Join(sourceDir, name)

	if err := os.WriteFile(sourcePath, content, 0600); err != nil {
		t.Fatal(err)
	}

	// Upload the file.
	upload := exec.Command(binary, "upload", sourcePath)

	upload.Env = append(
		os.Environ(),
		"GODRIVE_SERVER_URL="+server.URL,
	)

	if output, err := upload.CombinedOutput(); err != nil {
		t.Fatalf("upload failed: %v\n%s", err, output)
	}

	// Verify server-side content.
	stored, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(stored, content) {
		t.Fatal("stored file differs from original")
	}

	// Remove the original local file.
	if err := os.Remove(sourcePath); err != nil {
		t.Fatal(err)
	}

	// Download the file.
	download := exec.Command(
		binary, "download", name, destDir,
	)

	download.Env = append(
		os.Environ(),
		"GODRIVE_SERVER_URL="+server.URL,
	)

	if output, err := download.CombinedOutput(); err != nil {
		t.Fatalf("download failed: %v\n%s", err, output)
	}

	// Verify downloaded content.
	received, err := os.ReadFile(filepath.Join(destDir, name))
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(received, content) {
		t.Fatal("downloaded file differs from original")
	}
}
