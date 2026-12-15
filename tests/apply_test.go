package tests

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lancher-dev/lancher/internal/project"
	"github.com/lancher-dev/lancher/internal/storage"
)

// agentKit is a template meant to be applied to an existing project.
var agentKit = map[string]string{
	"CLAUDE.md":                       "kit",
	".claude/skills/review/SKILL.md":  "skill",
	".lancher.yaml":                   "description: Agent kit\nnext_steps: Restart the agent\n",
	".lancherignore":                  "*.log\n",
	".claude/skills/review/debug.log": "log",
}

func TestConflicts(t *testing.T) {
	src := t.TempDir()
	writeFile(t, filepath.Join(src, "same/file"), "new")
	writeFile(t, filepath.Join(src, "same/added"), "new")
	writeFile(t, filepath.Join(src, "missing/file"), "new")
	writeFile(t, filepath.Join(src, "dir-in-template/file"), "new")
	writeFile(t, filepath.Join(src, "lancher.yml"), "name: x\n")
	writeFile(t, filepath.Join(src, ".lancherignore"), "*.log\n")
	writeFile(t, filepath.Join(src, "trace.log"), "new")

	dst := t.TempDir()
	writeFile(t, filepath.Join(dst, "same/file"), "old")
	writeFile(t, filepath.Join(dst, "dir-in-template"), "a file")
	writeFile(t, filepath.Join(dst, "lancher.yml"), "old")
	writeFile(t, filepath.Join(dst, "trace.log"), "old")

	got, err := project.Conflicts(src, dst, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"dir-in-template", filepath.Join("same", "file")}; !slices.Equal(got, want) {
		t.Errorf("Conflicts() = %v, want %v", got, want)
	}

	withMeta, err := project.Conflicts(src, dst, true)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(withMeta, "lancher.yml") {
		t.Errorf("Conflicts() keeping lancher files = %v, want lancher.yml", withMeta)
	}
}

func TestApplyAddsFiles(t *testing.T) {
	isolateDataDir(t)
	addTemplate(t, "kit", agentKit)
	dest := t.TempDir()
	writeFile(t, filepath.Join(dest, "main.go"), "package main")

	out, err := runCLI(t, "apply", "kit", dest, "-y")
	if err != nil {
		t.Fatal(err)
	}
	assertExists(t, filepath.Join(dest, "main.go"))
	assertExists(t, filepath.Join(dest, "CLAUDE.md"))
	assertExists(t, filepath.Join(dest, ".claude/skills/review/SKILL.md"))
	assertMissing(t, filepath.Join(dest, ".claude/skills/review/debug.log"))
	assertMissing(t, filepath.Join(dest, ".lancher.yaml"))
	assertMissing(t, filepath.Join(dest, ".git"))
	for _, want := range []string{"Template 'kit' applied", "Restart the agent"} {
		if !strings.Contains(out, want) {
			t.Errorf("apply output lacks %q:\n%s", want, out)
		}
	}
}

func TestApplyDefaultsToCurrentDirectory(t *testing.T) {
	isolateDataDir(t)
	addTemplate(t, "kit", agentKit)
	dest := t.TempDir()
	t.Chdir(dest)

	if _, err := runCLI(t, "apply", "kit", "-y"); err != nil {
		t.Fatal(err)
	}
	assertExists(t, filepath.Join(dest, "CLAUDE.md"))
}

func TestApplyOverwriteNeedsForce(t *testing.T) {
	isolateDataDir(t)
	addTemplate(t, "kit", agentKit)
	dest := t.TempDir()
	writeFile(t, filepath.Join(dest, "CLAUDE.md"), "mine")

	_, err := runCLI(t, "apply", "kit", dest, "-y")
	if err == nil || !strings.Contains(err.Error(), "would overwrite CLAUDE.md") {
		t.Fatalf("apply over an existing file: err = %v", err)
	}
	assertMissing(t, filepath.Join(dest, ".claude"))
	if data, _ := os.ReadFile(filepath.Join(dest, "CLAUDE.md")); string(data) != "mine" {
		t.Errorf("CLAUDE.md = %q, want it untouched", data)
	}

	if _, err := runCLI(t, "apply", "kit", dest, "-y", "--force"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(dest, "CLAUDE.md")); string(data) != "kit" {
		t.Errorf("CLAUDE.md = %q after --force, want it overwritten", data)
	}
}

func TestApplyJSON(t *testing.T) {
	isolateDataDir(t)
	addTemplate(t, "kit", agentKit)
	dest := t.TempDir()
	writeFile(t, filepath.Join(dest, "CLAUDE.md"), "mine")

	stdout, stderr, err := runCLISplit(t, "apply", "kit", dest, "--json", "--force")
	if err != nil {
		t.Fatalf("apply --json failed: %v\n%s", err, stderr)
	}
	var got struct {
		Template    string
		Path        string
		Overwritten []string
		NextSteps   string `json:"next_steps"`
	}
	decodeJSON(t, stdout, &got)

	if got.Template != "kit" || got.Path != dest || got.NextSteps != "Restart the agent" {
		t.Errorf("apply --json = %+v", got)
	}
	if !slices.Equal(got.Overwritten, []string{"CLAUDE.md"}) {
		t.Errorf("overwritten = %v, want CLAUDE.md", got.Overwritten)
	}
}

func TestApplyRejectsInvalidDirectories(t *testing.T) {
	isolateDataDir(t)
	addTemplate(t, "kit", agentKit)

	missing := filepath.Join(t.TempDir(), "missing")
	if _, err := runCLI(t, "apply", "kit", missing, "-y"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("apply to a missing directory: err = %v", err)
	}

	stored, _ := storage.GetTemplatePath("kit")
	if _, err := runCLI(t, "apply", "kit", stored, "-y", "--force"); err == nil || !strings.Contains(err.Error(), "inside the template") {
		t.Errorf("apply into the template itself: err = %v", err)
	}
	if data, _ := os.ReadFile(filepath.Join(stored, "CLAUDE.md")); string(data) != "kit" {
		t.Errorf("template CLAUDE.md = %q, want it untouched", data)
	}
}
