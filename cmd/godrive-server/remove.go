package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"syscall"

	"github.com/Threedmix/godrive/internal/storage"
)

func removeHandler(store *storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")

		if err := store.Remove(name); err != nil {
			switch {
			case errors.Is(err, storage.ErrInvalidName):
				http.Error(
					w,
					"invalid file path",
					http.StatusBadRequest,
				)

			case errors.Is(err, os.ErrNotExist):
				http.Error(
					w,
					"file not found",
					http.StatusNotFound,
				)

			case errors.Is(err, syscall.ENOTEMPTY):
				http.Error(
					w,
					"directory is not empty",
					http.StatusConflict,
				)

			default:
				log.Printf("remove failed: %v", err)
				http.Error(
					w,
					"failed to remove file",
					http.StatusInternalServerError,
				)
			}

			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
