package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Repo struct {
	ID   string `json:"id"`
	Path string `json:"path"`
	Name string `json:"name"`
}

type Session struct {
	ID        string    `json:"id"`
	RepoID    string    `json:"repo_id"`
	Container string    `json:"container"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type State struct {
	mu       sync.Mutex
	path     string
	Repos    []Repo    `json:"repos"`
	Sessions []Session `json:"sessions"`
}

func LoadState(path string) (*State, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	s := &State{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("parse state: %w", err)
	}
	return s, nil
}

func (s *State) save() error {
	tmp := s.path + ".tmp"
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *State) ListRepos() []Repo {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Repo, len(s.Repos))
	copy(out, s.Repos)
	return out
}

func (s *State) FindRepo(id string) (Repo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.Repos {
		if r.ID == id {
			return r, true
		}
	}
	return Repo{}, false
}

func (s *State) AddRepo(path, name string) (Repo, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return Repo{}, fmt.Errorf("abs path: %w", err)
	}
	abs = filepath.Clean(abs)
	info, err := os.Stat(abs)
	if err != nil {
		return Repo{}, fmt.Errorf("stat: %w", err)
	}
	if !info.IsDir() {
		return Repo{}, fmt.Errorf("not a directory: %s", abs)
	}
	if name == "" {
		name = filepath.Base(abs)
	}
	id := repoID(abs)

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.Repos {
		if r.ID == id {
			return r, nil
		}
	}
	repo := Repo{ID: id, Path: abs, Name: name}
	s.Repos = append(s.Repos, repo)
	if err := s.save(); err != nil {
		return Repo{}, err
	}
	return repo, nil
}

func (s *State) RemoveRepo(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sess := range s.Sessions {
		if sess.RepoID == id {
			return fmt.Errorf("repo has active sessions; stop them first")
		}
	}
	idx := -1
	for i, r := range s.Repos {
		if r.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("repo not found")
	}
	s.Repos = append(s.Repos[:idx], s.Repos[idx+1:]...)
	return s.save()
}

func (s *State) ListSessions() []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Session, len(s.Sessions))
	copy(out, s.Sessions)
	return out
}

func (s *State) FindSession(id string) (Session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sess := range s.Sessions {
		if sess.ID == id {
			return sess, true
		}
	}
	return Session{}, false
}

func (s *State) AddSession(repoID string) (Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	found := false
	for _, r := range s.Repos {
		if r.ID == repoID {
			found = true
			break
		}
	}
	if !found {
		return Session{}, fmt.Errorf("repo not found")
	}
	id := randID(8)
	sess := Session{
		ID:        id,
		RepoID:    repoID,
		Container: "pier-" + id,
		Status:    "running",
		CreatedAt: time.Now().UTC(),
	}
	s.Sessions = append(s.Sessions, sess)
	if err := s.save(); err != nil {
		return Session{}, err
	}
	return sess, nil
}

func (s *State) SetSessionStatus(id, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, sess := range s.Sessions {
		if sess.ID == id {
			s.Sessions[i].Status = status
			_ = s.save()
			return
		}
	}
}

func (s *State) RemoveSession(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	for i, sess := range s.Sessions {
		if sess.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("session not found")
	}
	s.Sessions = append(s.Sessions[:idx], s.Sessions[idx+1:]...)
	return s.save()
}

func repoID(absPath string) string {
	sum := sha256.Sum256([]byte(absPath))
	return hex.EncodeToString(sum[:4])
}

func randID(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
