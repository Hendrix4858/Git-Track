package monitor

import (
	"path/filepath"
	"strings"

	"git-track/internal/git"
)

type RemoteStatus struct {
	Name   string
	Ahead  int
	Behind int
}

type Status struct {
	Path       string
	Name       string
	Branch     string
	HasChanges bool
	Remotes    []RemoteStatus
	Error      error
}

func Check(repoPath string) Status {
	s := Status{
		Path: repoPath,
		Name: filepath.Base(repoPath),
	}

	branch, err := git.CurrentBranch(repoPath)
	if err != nil {
		s.Error = err
		return s
	}
	s.Branch = branch

	out, err := git.StatusPorcelain(repoPath)
	if err != nil {
		s.Error = err
		return s
	}
	s.HasChanges = strings.TrimSpace(out) != ""

	return s
}

func CheckWithRemote(repoPath string) Status {
	s := Check(repoPath)
	if s.Error != nil {
		return s
	}

	if err := git.FetchAll(repoPath); err != nil {
		s.Error = err
		return s
	}

	remotesStr, err := git.Run(repoPath, "remote")
	if err != nil {
		return s
	}
	remoteNames := strings.Fields(remotesStr)

	for _, name := range remoteNames {
		url, err := git.Run(repoPath, "remote", "get-url", name)
		if err != nil {
			continue
		}
		rs := RemoteStatus{Name: name}

		ahead, behind, err := git.RevListAheadBehind(repoPath, name+"/"+s.Branch)
		if err != nil {
			_ = err
		} else {
			rs.Ahead = ahead
			rs.Behind = behind
		}
		_ = url
		s.Remotes = append(s.Remotes, rs)
	}

	return s
}
