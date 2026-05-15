package main

import (
	"cmp"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	StatusRunning = "running"
	StatusStopped = "stopped"
)

type Repo struct {
	ID   string `json:"id"`
	URL  string `json:"url"`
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

// saveLocked marshals under the caller's lock, then drops the lock for disk I/O.
func (s *State) saveLocked() error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	s.mu.Unlock()
	defer s.mu.Lock()
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *State) ListRepos() []Repo {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Repos == nil {
		return []Repo{}
	}
	return slices.Clone(s.Repos)
}

func (s *State) FindRepo(id string) (Repo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.Repos, func(r Repo) bool { return r.ID == id })
	if i < 0 {
		return Repo{}, false
	}
	return s.Repos[i], true
}

func (s *State) AddRepo(url, name string) (Repo, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return Repo{}, fmt.Errorf("url required")
	}
	name = cmp.Or(name, nameFromURL(url))
	id := repoID(url)

	s.mu.Lock()
	defer s.mu.Unlock()
	if i := slices.IndexFunc(s.Repos, func(r Repo) bool { return r.ID == id }); i >= 0 {
		return s.Repos[i], nil
	}
	repo := Repo{ID: id, URL: url, Name: name}
	s.Repos = append(s.Repos, repo)
	if err := s.saveLocked(); err != nil {
		return Repo{}, err
	}
	return repo, nil
}

func (s *State) RemoveRepo(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if slices.ContainsFunc(s.Sessions, func(x Session) bool { return x.RepoID == id }) {
		return fmt.Errorf("repo has active sessions; stop them first")
	}
	i := slices.IndexFunc(s.Repos, func(r Repo) bool { return r.ID == id })
	if i < 0 {
		return fmt.Errorf("repo not found")
	}
	s.Repos = slices.Delete(s.Repos, i, i+1)
	return s.saveLocked()
}

func (s *State) ListSessions() []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Sessions == nil {
		return []Session{}
	}
	return slices.Clone(s.Sessions)
}

func (s *State) FindSession(id string) (Session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.Sessions, func(x Session) bool { return x.ID == id })
	if i < 0 {
		return Session{}, false
	}
	return s.Sessions[i], true
}

func (s *State) AddSession(repoID string) (Session, error) {
	rid, err := randID(8)
	if err != nil {
		return Session{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !slices.ContainsFunc(s.Repos, func(r Repo) bool { return r.ID == repoID }) {
		return Session{}, fmt.Errorf("repo not found")
	}
	sess := Session{
		ID:        rid,
		RepoID:    repoID,
		Container: "pier-" + rid,
		Status:    StatusRunning,
		CreatedAt: time.Now().UTC(),
	}
	s.Sessions = append(s.Sessions, sess)
	if err := s.saveLocked(); err != nil {
		return Session{}, err
	}
	return sess, nil
}

func (s *State) SetSessionStatus(id, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.Sessions, func(x Session) bool { return x.ID == id })
	if i < 0 || s.Sessions[i].Status == status {
		return
	}
	s.Sessions[i].Status = status
	_ = s.saveLocked()
}

func (s *State) RemoveSession(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.Sessions, func(x Session) bool { return x.ID == id })
	if i < 0 {
		return fmt.Errorf("session not found")
	}
	s.Sessions = slices.Delete(s.Sessions, i, i+1)
	return s.saveLocked()
}

func repoID(url string) string {
	sum := sha256.Sum256([]byte(url))
	return hex.EncodeToString(sum[:4])
}

func nameFromURL(url string) string {
	s := url
	if i := strings.LastIndex(s, "/"); i >= 0 {
		s = s[i+1:]
	} else if i := strings.LastIndex(s, ":"); i >= 0 {
		s = s[i+1:]
	}
	s = strings.TrimSuffix(s, ".git")
	if s == "" {
		return url
	}
	return s
}

func randID(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
