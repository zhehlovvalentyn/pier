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
	mux.HandleFunc("GET /api/repos", authMW(token, listReposHandler(state)))
	mux.HandleFunc("POST /api/repos", authMW(token, createRepoHandler(state)))
	mux.HandleFunc("DELETE /api/repos/{id}", authMW(token, deleteRepoHandler(state)))
	mux.HandleFunc("GET /api/repos/{id}/creds", authMW(token, repoCredsHandler(state)))
	mux.HandleFunc("GET /api/sessions", authMW(token, listSessionsHandler(state)))
	mux.HandleFunc("POST /api/sessions", authMW(token, createSessionHandler(state)))
	mux.HandleFunc("DELETE /api/sessions/{id}", authMW(token, deleteSessionHandler(state)))
	mux.HandleFunc("GET /api/sessions/{id}/git", authMW(token, sessionGitHandler(state)))
	mux.HandleFunc("GET /api/sessions/{id}/pty", authMW(token, wsPTYHandler(state)))

	log.Printf("pier ready at http://%s/?token=%s", listenAddr, token)
	log.Printf("state: %s  token: %s", statePath, tokenPath)
	log.Fatal(http.ListenAndServe(listenAddr, mux))
}
