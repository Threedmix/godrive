package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"

	"github.com/Threedmix/godrive/internal/serverconfig"
	"github.com/Threedmix/godrive/internal/storage"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "OK")
}

func main() {
	configPath := flag.String(
		"config",
		"",
		"path to server configuration file",
	)
	flag.Parse()

	cfg := serverconfig.Default()

	if *configPath != "" {
		loadedConfig, err := serverconfig.Load(*configPath)
		if err != nil {
			log.Fatalf("load server config: %v", err)
		}

		cfg = loadedConfig
	}

	if err := serverconfig.Validate(cfg); err != nil {
		log.Fatalf("invalid server config: %v", err)
	}

	store, err := storage.New(cfg.DataDir)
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

	addr := net.JoinHostPort(
		cfg.ListenAddr,
		strconv.Itoa(cfg.Port),
	)

	log.Printf("GoDrive server started on %s", addr)
	log.Printf("Storage directory: %s", cfg.DataDir)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
