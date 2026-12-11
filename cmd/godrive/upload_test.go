package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestUpload(t *testing.T) {
	name := "Мой файл #1.txt"
	content := "Hello, GoDrive!"

	path := filepath.Join(t.TempDir(), name)

	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPut {
				t.Errorf("unexpected method: %s", r.Method)
			}

			if r.URL.Path != "/files/"+name {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			if r.ContentLength != int64(len(content)) {
				t.Errorf("unexpected content length: %d", r.ContentLength)
			}

			data, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read request body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			if string(data) != content {
				t.Errorf("expected %q, got %q", content, string(data))
			}

			w.WriteHeader(http.StatusNoContent)
		},
	))
	defer server.Close()

	if err := upload(server.Client(), server.URL, path, ""); err != nil {
		t.Fatal(err)
	}
}

func TestUploadNestedPath(t *testing.T) {
	name := "photo.jpg"
	content := "Hello, GoDrive!"
	remotePath := "documents/photos/" + name

	localPath := filepath.Join(t.TempDir(), name)

	if err := os.WriteFile(localPath, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			expectedPath := "/files/" + remotePath

			if r.URL.Path != expectedPath {
				t.Errorf("expected path %q, got %q", expectedPath, r.URL.Path)
			}

			data, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatal(err)
			}

			if string(data) != content {
				t.Errorf("expected %q, got %q", content, string(data))
			}

			w.WriteHeader(http.StatusNoContent)
		},
	))
	defer server.Close()

	if err := upload(server.Client(), server.URL, localPath, remotePath); err != nil {
		t.Fatal(err)
	}
}

func TestUploadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.txt")

	err := upload(&http.Client{}, "http://127.0.0.1", path, "")

	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}
