package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/Threedmix/godrive/internal/storage"
)

func uploadHandler(store *storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")

		err := store.Save(name, r.Body)
		if err != nil {
			if errors.Is(err, storage.ErrInvalidName) {
				http.Error(w, "invalid file name", http.StatusBadRequest)
				return
			}

			log.Printf("upload failed: %v", err)

			http.Error(w, "failed to save file", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
