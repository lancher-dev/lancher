package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lancher-dev/lancher/internal/storage"
)

// commitFile writes content to main.go in repo and commits it.
func commitFile(t *testing.T, repo, content string) {
	t.Helper()
	writeFile(t, filepath.Join(repo, "main.go"), content)
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-q", "-m", content)
}

func assertStoredContent(t *testing.T, name, want string) {
	t.Helper()
	stored, err := storage.GetTemplatePath(name)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(stored, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Errorf("%s main.go = %q, want %q", name, data, want)
	}
}

func TestAddRefTag(t *testing.T) {
	gitEnv(t)
	isolateDataDir(t)
	repo := filepath.Join(t.TempDir(), "tpl.git")
	git(t, filepath.Dir(repo), "init", "-q", "-b", "main", repo)
	commitFile(t, repo, "v1")
	git(t, repo, "tag", "v1")
	commitFile(t, repo, "v2")

	if _, err := runCLI(t, "add", repo, "--ref", "v1"); err != nil {
		t.Fatalf("add --ref failed: %v", err)
	}
	assertStoredContent(t, "tpl", "v1")
	if got := loadManifest(t).Templates["tpl"].Track; got != "v1" {
		t.Errorf("track = %q, want v1", got)
	}
	if out, err := runCLI(t, "info", "tpl"); err != nil || !strings.Contains(out, "Tracks: v1") {
		t.Errorf("info = %q, %v; want the tracked ref", out, err)
	}

	commitFile(t, repo, "v3")
	if _, err := runCLI(t, "sync", "tpl"); err != nil {
		t.Fatal(err)
	}
	assertStoredContent(t, "tpl", "v1")
}

func TestAddRefBranch(t *testing.T) {
	gitEnv(t)
	isolateDataDir(t)
	repo := filepath.Join(t.TempDir(), "tpl.git")
	git(t, filepath.Dir(repo), "init", "-q", "-b", "main", repo)
	commitFile(t, repo, "main")
	git(t, repo, "checkout", "-q", "-b", "next")
	commitFile(t, repo, "next v1")
	git(t, repo, "checkout", "-q", "main")

	if _, err := runCLI(t, "add", repo, "--ref", "next"); err != nil {
		t.Fatalf("add --ref failed: %v", err)
	}
	assertStoredContent(t, "tpl", "next v1")

	git(t, repo, "checkout", "-q", "next")
	commitFile(t, repo, "next v2")
	git(t, repo, "checkout", "-q", "main")
	commitFile(t, repo, "main v2")

	if _, err := runCLI(t, "sync"); err != nil {
		t.Fatal(err)
	}
	assertStoredContent(t, "tpl", "next v2")
}

func TestAddRefNeedsGitSource(t *testing.T) {
	isolateDataDir(t)
	src := filepath.Join(t.TempDir(), "web")
	writeFile(t, filepath.Join(src, "index.html"), "hi")

	if _, err := runCLI(t, "add", src, "--ref", "v1"); err == nil || !strings.Contains(err.Error(), "needs a git source") {
		t.Errorf("add --ref of a directory: err = %v", err)
	}
}
