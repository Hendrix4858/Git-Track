package git

import (
	"errors"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

type nativeBackend struct{}

func (b *nativeBackend) Name() string { return "go-git" }

func (b *nativeBackend) IsRepo(path string) bool {
	_, err := gogit.PlainOpen(path)
	return err == nil
}

func (b *nativeBackend) CurrentBranch(path string) (string, error) {
	r, err := gogit.PlainOpen(path)
	if err != nil {
		return "", err
	}
	ref, err := r.Reference(plumbing.HEAD, false)
	if err != nil {
		if errors.Is(err, plumbing.ErrReferenceNotFound) {
			return "", nil
		}
		return "", err
	}
	if ref.Type() == plumbing.SymbolicReference {
		return ref.Target().Short(), nil
	}
	return ref.Hash().String()[:7], nil
}

func (b *nativeBackend) HasChanges(path string) (bool, error) {
	r, err := gogit.PlainOpen(path)
	if err != nil {
		return false, err
	}
	w, err := r.Worktree()
	if err != nil {
		return false, err
	}
	st, err := w.StatusWithOptions(gogit.StatusOptions{Strategy: gogit.Preload})
	if err != nil {
		return false, err
	}
	return !st.IsClean(), nil
}
