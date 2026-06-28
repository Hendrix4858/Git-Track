package monitor

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"git-track/internal/git"
)

func TestCheckClean(t *testing.T) {
	repoPath := createTempRepo(t)

	st := Check(git.NewNativeBackend(), repoPath, false)
	if st.Error != nil {
		t.Fatalf("Check failed: %v", st.Error)
	}
	if st.HasChanges {
		t.Error("expected clean repo, but HasChanges is true")
	}
	if st.Branch != "main" && st.Branch != "master" {
		t.Errorf("expected branch main or master, got %s", st.Branch)
	}
	if st.Path != repoPath {
		t.Errorf("expected path %s, got %s", repoPath, st.Path)
	}
	if st.Name != filepath.Base(repoPath) {
		t.Errorf("expected name %s, got %s", filepath.Base(repoPath), st.Name)
	}
}

func TestCheckDirty(t *testing.T) {
	repoPath := createTempRepo(t)

	if err := os.WriteFile(filepath.Join(repoPath, "test.txt"), []byte("hello"), 0644); err != nil {
		t.Fatalf("cannot create test file: %v", err)
	}

	st := Check(git.NewNativeBackend(), repoPath, false)
	if st.Error != nil {
		t.Fatalf("Check failed: %v", st.Error)
	}
	if !st.HasChanges {
		t.Error("expected dirty repo, but HasChanges is false")
	}
}

func TestCheckStagedChanges(t *testing.T) {
	repoPath := createTempRepo(t)

	filePath := filepath.Join(repoPath, "test.txt")
	if err := os.WriteFile(filePath, []byte("hello"), 0644); err != nil {
		t.Fatalf("cannot create test file: %v", err)
	}

	cmd := exec.Command("git", "add", "test.txt")
	cmd.Dir = repoPath
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git add failed: %v\n%s", err, out)
	}

	st := Check(git.NewNativeBackend(), repoPath, false)
	if st.Error != nil {
		t.Fatalf("Check failed: %v", st.Error)
	}
	if !st.HasChanges {
		t.Error("expected dirty repo with staged changes, but HasChanges is false")
	}
}

func TestCheckModifiedAfterCommit(t *testing.T) {
	repoPath := createTempRepo(t)

	filePath := filepath.Join(repoPath, "test.txt")
	if err := os.WriteFile(filePath, []byte("modified"), 0644); err != nil {
		t.Fatalf("cannot create test file: %v", err)
	}

	st := Check(git.NewNativeBackend(), repoPath, false)
	if st.Error != nil {
		t.Fatalf("Check failed: %v", st.Error)
	}
	if !st.HasChanges {
		t.Error("expected dirty repo, but HasChanges is false")
	}
}

func TestCheckNotFound(t *testing.T) {
	st := Check(git.NewNativeBackend(), "/nonexistent/path", false)

	if !st.NotFound {
		t.Fatal("expected NotFound for nonexistent path")
	}
	if st.HasChanges {
		t.Error("expected HasChanges to be false on not found")
	}
	if st.Error != nil {
		t.Errorf("expected no error for not found, got: %v", st.Error)
	}
}

func createTempRepo(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()

	cmd := exec.Command("git", "init", "--initial-branch=main")
	cmd.Dir = tmpDir
	if out, err := cmd.CombinedOutput(); err != nil {
		cmd2 := exec.Command("git", "init")
		cmd2.Dir = tmpDir
		if out2, err2 := cmd2.CombinedOutput(); err2 != nil {
			t.Fatalf("git init failed: %v\n%s", err2, out2)
		}
		_ = out
	}

	gitDir := tmpDir

	exec.Command("git", "-C", gitDir, "config", "user.email", "test@test.com").Run()
	exec.Command("git", "-C", gitDir, "config", "user.name", "Test").Run()

	readmePath := filepath.Join(gitDir, "README.md")
	if err := os.WriteFile(readmePath, []byte("# test\n"), 0644); err != nil {
		t.Fatalf("cannot create README: %v", err)
	}

	exec.Command("git", "-C", gitDir, "add", ".").Run()
	if out, err := exec.Command("git", "-C", gitDir, "commit", "-m", "initial").CombinedOutput(); err != nil {
		cmd := exec.Command("git", "-C", gitDir, "-c", "user.email=test@test.com", "-c", "user.name=Test", "commit", "-m", "initial")
		if runtime.GOOS == "windows" {
			cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1")
		}
		if out2, err2 := cmd.CombinedOutput(); err2 != nil {
			t.Fatalf("git commit failed: %v\n%s", err2, out2)
		}
		_ = out
	}

	return gitDir
}
