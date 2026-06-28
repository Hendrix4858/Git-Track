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

func Check(backend git.Backend, repoPath string, remote bool) Status {
	s := Status{
		Path: repoPath,
		Name: filepath.Base(repoPath),
	}

	if _, err := os.Stat(repoPath); os.IsNotExist(err) {
		s.NotFound = true
		return s
	}

	repo, err := backend.OpenRepo(repoPath)
	if err != nil {
		s.Error = err
		return s
	}

	branch, err := repo.CurrentBranch()
	if err != nil {
		s.Error = err
		return s
	}
	s.Branch = branch

	hasChanges, err := repo.HasChanges()
	if err != nil {
		s.Error = err
		return s
	}
	s.HasChanges = hasChanges

	if remote {
		ahead, behind, err := repo.AheadBehind()
		if err == nil {
			s.Ahead = ahead
			s.Behind = behind
		}
	}

	return s
}
