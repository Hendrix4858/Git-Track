package git

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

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
	if st.IsClean() {
		return false, nil
	}

	cmd := exec.Command("git", "-C", path, "status", "--porcelain")
	out, err := cmd.Output()
	if err != nil {
		return true, nil
	}
	return strings.TrimSpace(string(out)) != "", nil
}

func (b *nativeBackend) AheadBehind(path string) (int, int, error) {
	r, err := gogit.PlainOpen(path)
	if err != nil {
		return 0, 0, err
	}

	headRef, err := r.Reference(plumbing.HEAD, false)
	if err != nil || headRef.Type() != plumbing.SymbolicReference {
		return 0, 0, fmt.Errorf("no upstream")
	}

	branch := headRef.Target().Short()
	remoteName := plumbing.NewRemoteReferenceName("origin", branch)
	remoteRef, err := r.Reference(remoteName, false)
	if err != nil {
		return 0, 0, fmt.Errorf("no upstream")
	}

	headHash := headRef.Hash()
	remoteHash := remoteRef.Hash()

	if headHash == remoteHash {
		return 0, 0, nil
	}

	headAncestors := collectAncestors(r, headHash, remoteHash)
	remoteAncestors := collectAncestors(r, remoteHash, headHash)

	var ahead, behind int
	for h := range headAncestors {
		if !remoteAncestors[h] {
			ahead++
		}
	}
	for h := range remoteAncestors {
		if !headAncestors[h] {
			behind++
		}
	}
	return ahead, behind, nil
}

func collectAncestors(r *gogit.Repository, start, stop plumbing.Hash) map[plumbing.Hash]bool {
	result := make(map[plumbing.Hash]bool)
	stack := []plumbing.Hash{start}
	for len(stack) > 0 {
		h := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if h == stop || result[h] {
			continue
		}
		result[h] = true
		c, err := r.CommitObject(h)
		if err != nil {
			continue
		}
		for _, parent := range c.ParentHashes {
			stack = append(stack, parent)
		}
	}
	return result
}
