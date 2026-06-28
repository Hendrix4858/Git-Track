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

func (b *cliBackend) AheadBehind(path string) (int, int, error) {
	out, err := b.run(path, "rev-list", "--count", "--left-right", "HEAD...@{upstream}")
	if err != nil {
		return 0, 0, err
	}
	parts := strings.SplitN(out, "\t", 2)
	if len(parts) != 2 {
		return 0, 0, nil
	}
	var ahead, behind int
	fmt.Sscanf(parts[0], "%d", &ahead)
	fmt.Sscanf(parts[1], "%d", &behind)
	return ahead, behind, nil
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
