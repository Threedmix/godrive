package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Threedmix/godrive/internal/storage"
)

func TestDownloadHandler(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	content := "Hello, GoDrive!"

	err = store.Save("hello.txt", strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /files/{name}", downloadHandler(store))

	req := httptest.NewRequest(
		http.MethodGet,
		"/files/hello.txt",
		nil,
	)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if rec.Body.String() != content {
		t.Errorf("expected %q, got %q", content, rec.Body.String())
	}
}

func TestDownloadMissingFile(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /files/{name}", downloadHandler(store))

	req := httptest.NewRequest(
		http.MethodGet,
		"/files/missing.txt",
		nil,
	)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}
