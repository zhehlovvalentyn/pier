package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func listSessionsHandler(s *State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessions := s.ListSessions()
		running, err := runningContainers()
		if err != nil {
			log.Printf("list containers: %v", err)
		}
		for i, sess := range sessions {
			actual := StatusStopped
			if running[sess.Container] {
				actual = StatusRunning
			}
			sessions[i].Status = actual
			if sess.Status != actual {
				s.SetSessionStatus(sess.ID, actual)
			}
		}
		writeJSON(w, http.StatusOK, sessions)
	}
}

func createSessionHandler(s *State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			RepoID      string       `json:"repo_id"`
			Credentials *Credentials `json:"credentials,omitempty"`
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
		if err := dockerRunDetached(sess.Container, sess.ID, repo.URL, repo.ID, os.Getenv("HOME"), body.Credentials); err != nil {
			_ = s.RemoveSession(sess.ID)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, sess)
	}
}

func deleteSessionHandler(s *State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		sess, ok := s.FindSession(id)
		if !ok {
			http.Error(w, "session not found", http.StatusNotFound)
			return
		}
		_ = dockerStop(sess.Container)
		_ = dockerVolumeRm("pier-workspace-" + sess.ID)
		if err := s.RemoveSession(id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
