package tests

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/lancher-dev/lancher/internal/config"
)

const describedConfig = `description: Static web starter
next_steps: |
  Open index.html
  Deploy with make deploy
`

func TestConfigNextSteps(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".lancher.yaml"), describedConfig)

	result := config.LoadConfigWithDetails(dir)
	if result.Err != nil {
		t.Fatal(result.Err)
	}
	if len(result.Unknown) != 0 {
		t.Errorf("Unknown = %v, want none", result.Unknown)
	}
	if got := result.Config.NextSteps; got != "Open index.html\nDeploy with make deploy" {
		t.Errorf("NextSteps = %q, want it without the trailing newline", got)
	}
}

func TestNewShowsNextSteps(t *testing.T) {
	isolateDataDir(t)
	addTemplate(t, "web", map[string]string{".lancher.yaml": describedConfig})
	dest := filepath.Join(t.TempDir(), "app")

	out, err := runCLI(t, "new", "web", dest, "-y")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Next steps:\n  Open index.html\n  Deploy with make deploy\n") {
		t.Errorf("new output lacks the next steps:\n%s", out)
	}
}

func TestInfoShowsNextSteps(t *testing.T) {
	isolateDataDir(t)
	addTemplate(t, "web", map[string]string{".lancher.yaml": describedConfig})

	out, err := runCLI(t, "info", "web")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "      Deploy with make deploy") {
		t.Errorf("info output lacks the next steps:\n%s", out)
	}
}
