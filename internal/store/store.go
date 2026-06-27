package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Repo struct {
	Path string `json:"path"`
}

type Store struct {
	filePath string
}

func New() (*Store, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("cannot get user config dir: %w", err)
	}
	dir := filepath.Join(configDir, "git-track")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("cannot create config dir %s: %w", dir, err)
	}
	return &Store{filePath: filepath.Join(dir, "repos.json")}, nil
}

func NewWithFile(filePath string) (*Store, error) {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("cannot create directory %s: %w", dir, err)
	}
	return &Store{filePath: filePath}, nil
}

func (s *Store) Add(repoPath string) error {
	repos, err := s.List()
	if err != nil {
		return err
	}

	normalized := normalizePath(repoPath)
	for _, r := range repos {
		if normalizePath(r.Path) == normalized {
			return fmt.Errorf("repo already tracked: %s", repoPath)
		}
	}

	repos = append(repos, Repo{Path: repoPath})
	return s.save(repos)
}

func (s *Store) Remove(repoPath string) error {
	repos, err := s.List()
	if err != nil {
		return err
	}

	normalized := normalizePath(repoPath)
	filtered := make([]Repo, 0, len(repos))
	found := false
	for _, r := range repos {
		if normalizePath(r.Path) == normalized {
			found = true
			continue
		}
		filtered = append(filtered, r)
	}
	if !found {
		return fmt.Errorf("repo not found: %s", repoPath)
	}
	return s.save(filtered)
}

func (s *Store) List() ([]Repo, error) {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Repo{}, nil
		}
		return nil, fmt.Errorf("cannot read repos file: %w", err)
	}
	var repos []Repo
	if err := json.Unmarshal(data, &repos); err != nil {
		return nil, fmt.Errorf("cannot parse repos file: %w", err)
	}
	return repos, nil
}

func (s *Store) save(repos []Repo) error {
	data, err := json.MarshalIndent(repos, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot marshal repos: %w", err)
	}
	if err := os.WriteFile(s.filePath, data, 0644); err != nil {
		return fmt.Errorf("cannot write repos file: %w", err)
	}
	return nil
}

func normalizePath(p string) string {
	p = filepath.Clean(p)
	p = strings.ReplaceAll(p, "/", string(filepath.Separator))
	return strings.ToLower(p)
}
