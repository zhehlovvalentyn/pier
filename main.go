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
	pierDir := filepath.Join(home, ".pier")
	statePath := filepath.Join(pierDir, "state.json")
	tokenPath := filepath.Join(pierDir, "token")

	state, err := LoadState(statePath)
	if err != nil {
		log.Fatalf("load state: %v", err)
	}
	token, err := LoadOrCreateToken(tokenPath)
	if err != nil {
		log.Fatalf("load token: %v", err)
	}

	sub, err := fs.Sub(publicFS, "public")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/repos", authMW(token, reposHandler(state)))
	mux.HandleFunc("/api/repos/{id}", authMW(token, repoByIDHandler(state)))
	mux.HandleFunc("/api/sessions", authMW(token, sessionsHandler(state)))
	mux.HandleFunc("/api/sessions/{id}", authMW(token, sessionByIDHandler(state)))
	mux.HandleFunc("/api/sessions/{id}/pty", authMW(token, wsPTYHandler(state)))

	log.Printf("pier ready at http://%s/?token=%s", listenAddr, token)
	log.Printf("state: %s  token: %s", statePath, tokenPath)
	log.Fatal(http.ListenAndServe(listenAddr, mux))
}
