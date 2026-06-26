package git

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

func Run(repoPath string, args ...string) (string, error) {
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

func IsRepo(path string) bool {
	out, err := Run(path, "rev-parse", "--git-dir")
	return err == nil && out != ""
}

func CurrentBranch(path string) (string, error) {
	return Run(path, "branch", "--show-current")
}

func StatusPorcelain(path string) (string, error) {
	return Run(path, "status", "--porcelain")
}

func FetchAll(path string) error {
	_, err := Run(path, "fetch", "--all", "--quiet")
	return err
}

func RevListAheadBehind(path, remoteBranch string) (ahead, behind int, err error) {
	ref := "HEAD..." + remoteBranch
	out, err := Run(path, "rev-list", "--count", "--left-right", ref)
	if err != nil {
		return 0, 0, err
	}
	parts := strings.SplitN(out, "\t", 2)
	if len(parts) == 2 {
		fmt.Sscanf(parts[0], "%d", &ahead)
		fmt.Sscanf(parts[1], "%d", &behind)
	}
	return
}
