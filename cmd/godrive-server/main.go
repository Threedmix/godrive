package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Threedmix/godrive/internal/storage"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "OK")
}

func main() {
	store, err := storage.New("./data")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("PUT /files/{name...}", uploadHandler(store))
	mux.HandleFunc("GET /files/{name...}", downloadHandler(store))
	mux.HandleFunc("DELETE /files/{name...}", removeHandler(store))
	mux.HandleFunc("GET /list", listHandler(store))
	mux.HandleFunc("PUT /directories/{name...}", mkdirHandler(store))
	mux.HandleFunc("POST /move", moveHandler(store))

	log.Println("GoDrive server started on 127.0.0.1:8080")

	if err := http.ListenAndServe("127.0.0.1:8080", mux); err != nil {
		log.Fatal(err)
	}
}
