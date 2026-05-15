package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

//go:embed public/*
var publicFS embed.FS

const (
	listenAddr = "127.0.0.1:9876"
	imageName  = "pier-sandbox"
)

func main() {
	home := os.Getenv("HOME")
	if home == "" {
		log.Fatal("HOME env var required")
	}
	statePath := filepath.Join(home, ".pier", "state.json")
	state, err := LoadState(statePath)
	if err != nil {
		log.Fatalf("load state: %v", err)
	}

	sub, err := fs.Sub(publicFS, "public")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/repos", reposHandler(state))
	mux.HandleFunc("/api/repos/{id}", repoByIDHandler(state))
	mux.HandleFunc("/api/sessions", sessionsHandler(state))
	mux.HandleFunc("/api/sessions/{id}", sessionByIDHandler(state))
	mux.HandleFunc("/api/sessions/{id}/pty", wsPTYHandler(state))

	log.Printf("pier listening on http://%s  (state=%s)", listenAddr, statePath)
	log.Fatal(http.ListenAndServe(listenAddr, mux))
}
