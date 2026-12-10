package main

import (
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/Threedmix/godrive/internal/storage"
)

func downloadHandler(store *storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")

		file, err := store.Open(name)
		if err != nil {
			switch {
			case errors.Is(err, storage.ErrInvalidName):
				http.Error(w, "invalid file name", http.StatusBadRequest)

			case errors.Is(err, os.ErrNotExist),
				errors.Is(err, storage.ErrNotRegular):
				http.Error(w, "file not found", http.StatusNotFound)

			default:
				log.Printf("download failed: %v", err)
				http.Error(w, "failed to open file", http.StatusInternalServerError)
			}

			return
		}
		defer file.Close()

		info, err := file.Stat()
		if err != nil {
			log.Printf("get file info: %v", err)
			http.Error(w, "failed to get file info", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/octet-stream")

		http.ServeContent(w, r, name, info.ModTime(), file)
	}
}
