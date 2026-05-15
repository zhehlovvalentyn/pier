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
			RepoID          string       `json:"repo_id"`
			Credentials     *Credentials `json:"credentials,omitempty"`
			SkipPermissions bool         `json:"skip_permissions"`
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
		if err := dockerRunDetached(sess.Container, repo.URL, repo.ID, os.Getenv("HOME"), body.Credentials, body.SkipPermissions); err != nil {
			_ = s.RemoveSession(sess.ID)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, sess)
	}
}

func sessionGitHandler(s *State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.FindSession(r.PathValue("id"))
		if !ok {
			http.Error(w, "session not found", http.StatusNotFound)
			return
		}
		resp := struct {
			Branch string `json:"branch"`
			Dirty  bool   `json:"dirty"`
		}{}
		branch, err := dockerExec(sess.Container, "git", "-C", "/workspace", "rev-parse", "--abbrev-ref", "HEAD")
		if err != nil {
			writeJSON(w, http.StatusOK, resp)
			return
		}
		resp.Branch = branch
		status, err := dockerExec(sess.Container, "git", "-C", "/workspace", "status", "--porcelain")
		if err == nil && status != "" {
			resp.Dirty = true
		}
		writeJSON(w, http.StatusOK, resp)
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
		if err := s.RemoveSession(id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
