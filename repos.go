package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func listReposHandler(s *State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.ListRepos())
	}
}

func createRepoHandler(s *State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			URL  string `json:"url"`
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		repo, err := s.AddRepo(body.URL, body.Name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusCreated, repo)
	}
}

func repoCredsHandler(s *State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if _, ok := s.FindRepo(id); !ok {
			http.Error(w, "repo not found", http.StatusNotFound)
			return
		}
		creds, err := probeRepoCreds(id)
		if err != nil {
			log.Printf("probe creds for %s: %v", id, err)
			http.Error(w, "probe failed", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, creds)
	}
}

func deleteRepoHandler(s *State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := s.RemoveRepo(id); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		_ = dockerVolumeRm("pier-home-" + id)
		_ = dockerVolumeRm("pier-workspace-" + id)
		w.WriteHeader(http.StatusNoContent)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
