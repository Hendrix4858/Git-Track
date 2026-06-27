package monitor

import (
	"path/filepath"

	"git-track/internal/git"
)

type Status struct {
	Path       string
	Name       string
	Branch     string
	HasChanges bool
	Error      error
}

func Check(backend git.Backend, repoPath string) Status {
	s := Status{
		Path: repoPath,
		Name: filepath.Base(repoPath),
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

	return s
}
