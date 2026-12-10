package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Threedmix/godrive/internal/storage"
)

func TestUploadHandler(t *testing.T) {
	root := t.TempDir()

	store, err := storage.New(root)
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /files/{name}", uploadHandler(store))

	content := "Hello, GoDrive!"

	req := httptest.NewRequest(
		http.MethodPut,
		"/files/hello.txt",
		strings.NewReader(content),
	)

	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", rec.Code)
	}

	data, err := os.ReadFile(filepath.Join(root, "hello.txt"))
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != content {
		t.Errorf("expected %q, got %q", content, string(data))
	}
}

func TestUploadInvalidName(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(
		http.MethodPut,
		"/files/test",
		strings.NewReader("test"),
	)

	req.SetPathValue("name", ".upload-forbidden")

	rec := httptest.NewRecorder()

	uploadHandler(store)(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}
