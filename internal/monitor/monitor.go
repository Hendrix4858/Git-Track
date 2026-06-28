package monitor

import (
	"os"
	"path/filepath"

	"git-track/internal/git"
)

type Status struct {
	Path       string
	Name       string
	Branch     string
	HasChanges bool
	Ahead      int
	Behind     int
	NotFound   bool
	Error      error
}

func Check(backend git.Backend, repoPath string) Status {
	s := Status{
		Path: repoPath,
		Name: filepath.Base(repoPath),
	}

	if _, err := os.Stat(repoPath); os.IsNotExist(err) {
		s.NotFound = true
		return s
	}

	branch, err := backend.CurrentBranch(repoPath)
	if err != nil {
		s.Error = err
		return s
	}
	s.Branch = branch

	hasChanges, err := backend.HasChanges(repoPath)
	if err != nil {
		s.Error = err
		return s
	}
	s.HasChanges = hasChanges

	ahead, behind, err := backend.AheadBehind(repoPath)
	if err == nil {
		s.Ahead = ahead
		s.Behind = behind
	}

	return s
}
