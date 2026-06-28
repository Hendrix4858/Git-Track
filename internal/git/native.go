package git

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	gogitignore "github.com/go-git/go-git/v5/plumbing/format/gitignore"
)

type nativeBackend struct{}

func (b *nativeBackend) Name() string { return "go-git" }

func (b *nativeBackend) IsRepo(path string) bool {
	_, err := gogit.PlainOpen(path)
	return err == nil
}

func (b *nativeBackend) OpenRepo(path string) (Repo, error) {
	r, err := gogit.PlainOpen(path)
	if err != nil {
		return nil, err
	}
	return &nativeRepo{r: r}, nil
}

type nativeRepo struct {
	r *gogit.Repository
}

func (nr *nativeRepo) CurrentBranch() (string, error) {
	ref, err := nr.r.Reference(plumbing.HEAD, false)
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

func (nr *nativeRepo) HasChanges() (bool, error) {
	w, err := nr.r.Worktree()
	if err != nil {
		return false, err
	}

	patterns, err := loadGlobalIgnorePatterns()
	if err == nil {
		w.Excludes = append(w.Excludes, patterns...)
	}

	st, err := w.Status()
	if err != nil {
		return false, err
	}
	return !st.IsClean(), nil
}

// loadGlobalIgnorePatterns reads the global gitignore file configured via
// core.excludesfile in ~/.gitconfig. Uses os.ReadFile instead of billy/osfs,
// which fails on Windows for dotfiles like .gitconfig.
func loadGlobalIgnorePatterns() ([]gogitignore.Pattern, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	excludesFile, err := readCoreExcludesFile(filepath.Join(home, ".gitconfig"))
	if err != nil || excludesFile == "" {
		return nil, err
	}

	return readPatternFile(expandPath(excludesFile))
}

func readCoreExcludesFile(cfgPath string) (string, error) {
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return "", err
	}

	inCore := false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inCore = strings.EqualFold(line, "[core]")
			continue
		}
		if inCore {
			if strings.HasPrefix(line, "[") {
				break
			}
			if idx := strings.IndexByte(line, '='); idx > 0 {
				key := strings.TrimSpace(line[:idx])
				if strings.EqualFold(key, "excludesfile") {
					return strings.TrimSpace(line[idx+1:]), nil
				}
			}
		}
	}
	return "", nil
}

func expandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, path[2:])
	}
	return path
}

func readPatternFile(path string) ([]gogitignore.Pattern, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var patterns []gogitignore.Pattern
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, gogitignore.ParsePattern(line, nil))
	}
	return patterns, nil
}

func (nr *nativeRepo) AheadBehind() (int, int, error) {
	headRef, err := nr.r.Reference(plumbing.HEAD, false)
	if err != nil || headRef.Type() != plumbing.SymbolicReference {
		return 0, 0, fmt.Errorf("no upstream")
	}

	branch := headRef.Target().Short()
	remoteName := plumbing.NewRemoteReferenceName("origin", branch)
	remoteRef, err := nr.r.Reference(remoteName, false)
	if err != nil {
		return 0, 0, fmt.Errorf("no upstream")
	}

	headHash := headRef.Hash()
	remoteHash := remoteRef.Hash()

	if headHash == remoteHash {
		return 0, 0, nil
	}

	headAncestors := collectAncestors(nr.r, headHash, remoteHash)
	remoteAncestors := collectAncestors(nr.r, remoteHash, headHash)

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
