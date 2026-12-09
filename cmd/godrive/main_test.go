package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	err := ping(server.Client(), server.URL)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPingUnexpectedStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		},
	))
	defer server.Close()

	err := ping(server.Client(), server.URL)

	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}
