package git

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type cliBackend struct{}

func (b *cliBackend) Name() string { return "git" }

func (b *cliBackend) IsRepo(path string) bool {
	out, err := b.run(path, "rev-parse", "--git-dir")
	return err == nil && out != ""
}

func (b *cliBackend) CurrentBranch(path string) (string, error) {
	return b.run(path, "branch", "--show-current")
}

func (b *cliBackend) HasChanges(path string) (bool, error) {
	out, err := b.run(path, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

func (b *cliBackend) run(repoPath string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = repoPath

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s failed: %w\nstderr: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimRight(stdout.String(), "\n"), nil
}
