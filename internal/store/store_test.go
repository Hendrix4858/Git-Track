package store

import (
	"path/filepath"
	"testing"
)

func TestAddAndList(t *testing.T) {
	s := newTestStore(t)

	if err := s.Add("/path/to/repo"); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	repos, err := s.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}
	if repos[0].Path != "/path/to/repo" {
		t.Errorf("expected /path/to/repo, got %s", repos[0].Path)
	}
}

func TestAddDuplicate(t *testing.T) {
	s := newTestStore(t)

	if err := s.Add("/path/to/repo"); err != nil {
		t.Fatalf("first Add failed: %v", err)
	}

	if err := s.Add("/path/to/repo"); err == nil {
		t.Fatal("expected error for duplicate add")
	}
}

func TestAddDuplicateNormalized(t *testing.T) {
	s := newTestStore(t)

	if err := s.Add(`E:\Workspace\Go\Git-Track`); err != nil {
		t.Fatalf("first Add failed: %v", err)
	}

	if err := s.Add(`e:\workspace\go\git-track`); err == nil {
		t.Fatal("expected error for duplicate add (different case)")
	}
}

func TestRemove(t *testing.T) {
	s := newTestStore(t)

	if err := s.Add("/path/to/repo"); err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	if err := s.Remove("/path/to/repo"); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}

	repos, _ := s.List()
	if len(repos) != 0 {
		t.Errorf("expected 0 repos after remove, got %d", len(repos))
	}
}

func TestRemoveNotFound(t *testing.T) {
	s := newTestStore(t)

	if err := s.Remove("/nonexistent"); err == nil {
		t.Fatal("expected error for removing nonexistent repo")
	}
}

func TestListEmpty(t *testing.T) {
	s := newTestStore(t)

	repos, err := s.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(repos) != 0 {
		t.Errorf("expected 0 repos, got %d", len(repos))
	}
}

func TestAddMultiple(t *testing.T) {
	s := newTestStore(t)

	paths := []string{"/a", "/b", "/c"}
	for _, p := range paths {
		if err := s.Add(p); err != nil {
			t.Fatalf("Add(%s) failed: %v", p, err)
		}
	}

	repos, _ := s.List()
	if len(repos) != 3 {
		t.Fatalf("expected 3 repos, got %d", len(repos))
	}
}

func TestRemovePreservesOthers(t *testing.T) {
	s := newTestStore(t)

	s.Add("/a")
	s.Add("/b")
	s.Add("/c")

	if err := s.Remove("/b"); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}

	repos, _ := s.List()
	if len(repos) != 2 {
		t.Fatalf("expected 2 repos after remove, got %d", len(repos))
	}
	if repos[0].Path != "/a" || repos[1].Path != "/c" {
		t.Errorf("unexpected repos: %+v", repos)
	}
}

func newTestStore(t *testing.T) *Store {
	t.Helper()
	tmpDir := t.TempDir()
	s, err := NewWithFile(filepath.Join(tmpDir, "repos.json"))
	if err != nil {
		t.Fatalf("NewWithFile failed: %v", err)
	}
	return s
}
