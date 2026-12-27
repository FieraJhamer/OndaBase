package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runTestGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestPublishChanges(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está disponible")
	}

	root := t.TempDir()
	remote := filepath.Join(t.TempDir(), "remote.git")
	runTestGit(t, "", "init", "--bare", remote)
	runTestGit(t, root, "init")
	runTestGit(t, root, "config", "user.name", "Test")
	runTestGit(t, root, "config", "user.email", "test@example.com")

	dataDir := filepath.Join(root, "web", "src", "data")
	uploads := filepath.Join(root, "web", "public", "uploads")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(uploads, 0755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"productos.json": "[]",
		"drops.json":     "[]",
		"config.json":    "{}",
	} {
		if err := os.WriteFile(filepath.Join(dataDir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	pagesDir := filepath.Join(root, "web", "src", "pages")
	if err := os.MkdirAll(pagesDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pagesDir, "index.astro"), []byte("inicio"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(uploads, "vieja.webp"), []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}

	runTestGit(t, root, "add", ".")
	runTestGit(t, root, "commit", "-m", "init")
	runTestGit(t, root, "remote", "add", "origin", remote)
	runTestGit(t, root, "push", "-u", "origin", "HEAD")
	branch := runTestGit(t, root, "rev-parse", "--abbrev-ref", "HEAD")

	// Managed changes plus an unrelated staged file that must stay untouched.
	if err := os.WriteFile(filepath.Join(dataDir, "productos.json"), []byte(`[{"id":"nuevo"}]`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(uploads, "nueva.webp"), []byte("new"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pagesDir, "index.astro"), []byte("inicio actualizado"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "otro.txt"), []byte("otro"), 0644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, root, "add", "otro.txt")

	if err := publishChanges(root); err != nil {
		t.Fatalf("publishChanges: %v", err)
	}

	if got := runTestGit(t, remote, "log", "-1", "--pretty=%s", branch); got != publishCommitMsg {
		t.Errorf("commit message = %q, want %q", got, publishCommitMsg)
	}
	files := runTestGit(t, remote, "show", "--name-only", "--pretty=format:", branch)
	if !strings.Contains(files, "web/src/data/productos.json") || !strings.Contains(files, "web/src/pages/index.astro") || !strings.Contains(files, "web/public/uploads/nueva.webp") {
		t.Errorf("remote commit files = %q", files)
	}
	if strings.Contains(files, "otro.txt") {
		t.Errorf("remote commit included unrelated file: %q", files)
	}
	if got := runTestGit(t, root, "diff", "--cached", "--name-only"); got != "otro.txt" {
		t.Errorf("staged unrelated file = %q, want otro.txt", got)
	}
	tags := strings.Fields(runTestGit(t, remote, "tag"))
	if len(tags) != 1 || !strings.HasPrefix(tags[0], "deploy-") {
		t.Errorf("remote tags = %v, want one deploy-* tag", tags)
	}
	commits := runTestGit(t, root, "rev-list", "--count", "HEAD")

	// Publishing with no new content still triggers a deploy tag without a new commit.
	if err := publishChanges(root); err != nil {
		t.Fatalf("second publish: %v", err)
	}
	if got := runTestGit(t, root, "rev-list", "--count", "HEAD"); got != commits {
		t.Errorf("second publish commits = %s, want %s", got, commits)
	}
	if got := len(strings.Fields(runTestGit(t, remote, "tag"))); got != 2 {
		t.Errorf("remote tags after republish = %d, want 2", got)
	}
}

func TestPublishChangesRequiresGitRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está disponible")
	}
	if err := publishChanges(t.TempDir()); err == nil {
		t.Fatal("expected error outside repo")
	}
}
