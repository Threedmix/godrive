package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDownload(t *testing.T) {
	name := "Мой файл #1.txt"
	content := "Hello, GoDrive!"

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("unexpected method: %s", r.Method)
			}

			if r.URL.Path != "/files/"+name {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			fmt.Fprint(w, content)
		},
	))
	defer server.Close()

	destDir := t.TempDir()

	err := download(server.Client(), server.URL, name, destDir)
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(destDir, name))
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != content {
		t.Errorf("expected %q, got %q", content, string(data))
	}
}

func TestDownloadMissingFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			http.NotFound(w, r)
		},
	))
	defer server.Close()

	destDir := t.TempDir()

	err := download(
		server.Client(),
		server.URL,
		"missing.txt",
		destDir,
	)

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	entries, err := os.ReadDir(destDir)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 0 {
		t.Error("unexpected files in destination directory")
	}
}

func TestDownloadInterrupted(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "100")
			fmt.Fprint(w, "partial content")
		},
	))
	defer server.Close()

	destDir := t.TempDir()
	path := filepath.Join(destDir, "hello.txt")

	err := os.WriteFile(path, []byte("original"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	err = download(
		server.Client(),
		server.URL,
		"hello.txt",
		destDir,
	)

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "original" {
		t.Errorf("original file was modified: %q", data)
	}

	entries, err := os.ReadDir(destDir)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Error("temporary files were not removed")
	}
}
