package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/Threedmix/godrive/internal/storage"
)

func listHandler(store *storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("path")

		entries, err := store.List(name)
		if err != nil {
			switch {
			case errors.Is(err, storage.ErrInvalidName):
				http.Error(w, "invalid directory path", http.StatusBadRequest)

			case errors.Is(err, os.ErrNotExist):
				http.Error(w, "directory not found", http.StatusNotFound)

			default:
				log.Printf("list failed: %v", err)
				http.Error(w, "failed to list directory", http.StatusInternalServerError)
			}

			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(entries); err != nil {
			log.Printf("encode directory entries: %v", err)
		}
	}
}
