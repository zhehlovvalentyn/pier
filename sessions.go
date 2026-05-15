package main

import (
	"encoding/json"
	"net/http"
	"os"
)

func sessionsHandler(s *State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			sessions := s.ListSessions()
			for i, sess := range sessions {
				if !dockerRunning(sess.Container) {
					sessions[i].Status = "stopped"
				}
			}
			writeJSON(w, http.StatusOK, sessions)
		case http.MethodPost:
			var body struct {
				RepoID string `json:"repo_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, "bad json", http.StatusBadRequest)
				return
			}
			repo, ok := s.FindRepo(body.RepoID)
			if !ok {
				http.Error(w, "repo not found", http.StatusNotFound)
				return
			}
			sess, err := s.AddSession(repo.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if err := dockerRunDetached(sess.Container, repo.Path, repo.ID, os.Getenv("HOME")); err != nil {
				_ = s.RemoveSession(sess.ID)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusCreated, sess)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func sessionByIDHandler(s *State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		sess, ok := s.FindSession(id)
		if !ok {
			http.Error(w, "session not found", http.StatusNotFound)
			return
		}
		_ = dockerStop(sess.Container)
		if err := s.RemoveSession(id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
