package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/Threedmix/godrive/internal/storage"
)

func mkdirHandler(store *storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")

		if err := store.Mkdir(name); err != nil {
			if errors.Is(err, storage.ErrInvalidName) {
				http.Error(
					w,
					"invalid directory path",
					http.StatusBadRequest,
				)
				return
			}

			log.Printf("mkdir failed: %v", err)
			http.Error(
				w,
				"failed to create directory",
				http.StatusInternalServerError,
			)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
