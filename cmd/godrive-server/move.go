package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/Threedmix/godrive/internal/storage"
)

type moveRequest struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
}

func moveHandler(store *storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req moveRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		if err := store.Move(req.Source, req.Destination); err != nil {
			switch {
			case errors.Is(err, storage.ErrInvalidName):
				http.Error(w, "invalid file path", http.StatusBadRequest)

			case errors.Is(err, os.ErrNotExist):
				http.Error(w, "source not found", http.StatusNotFound)

			default:
				log.Printf("move failed: %v", err)
				http.Error(w, "failed to move file", http.StatusInternalServerError)
			}

			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
