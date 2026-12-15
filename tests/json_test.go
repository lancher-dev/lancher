package tests

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lancher-dev/lancher/internal/cli"
)

// runCLISplit runs lancher with args and returns what the command wrote to
// its output and error streams, apart.
func runCLISplit(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	root := cli.NewRootCmd()
	root.SetArgs(args)
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	err := root.Execute()
	return stdout.String(), stderr.String(), err
}

// decodeJSON decodes out into v, failing the test when out is not JSON only.
func decodeJSON(t *testing.T, out string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(out), v); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
}

type infoJSON struct {
	Name         string
	Kind         string
	DisplayName  string `json:"display_name"`
	Tags         []string
	Hooks        []string
	NextSteps    string   `json:"next_steps"`
	ConfigFile   string   `json:"config_file"`
	LancherFiles []string `json:"lancher_files"`
	Warnings     []string
}

func TestInfoJSON(t *testing.T) {
	isolateDataDir(t)
	addTemplate(t, "web", map[string]string{".lancher.yaml": taggedConfig + "extra: 1\n"})

	out, err := runCLI(t, "info", "web", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var got infoJSON
	decodeJSON(t, out, &got)

	if got.Name != "web" || got.Kind != "local" || got.DisplayName != "Web Starter" {
		t.Errorf("info --json = %+v", got)
	}
	if !slices.Equal(got.Hooks, []string{"echo hook-output"}) || !slices.Equal(got.Tags, []string{"web", "html"}) {
		t.Errorf("hooks = %v, tags = %v", got.Hooks, got.Tags)
	}
	if got.NextSteps != "Open index.html\nDeploy with make deploy" {
		t.Errorf("next_steps = %q", got.NextSteps)
	}
	if got.ConfigFile != ".lancher.yaml" || !slices.Equal(got.LancherFiles, []string{".lancher.yaml"}) {
		t.Errorf("config_file = %q, lancher_files = %v", got.ConfigFile, got.LancherFiles)
	}
	if len(got.Warnings) != 1 || !strings.Contains(got.Warnings[0], "extra") {
		t.Errorf("warnings = %v, want the unknown key", got.Warnings)
	}
}

func TestInfoJSONWithoutConfig(t *testing.T) {
	isolateDataDir(t)
	addTemplate(t, "bare", map[string]string{"a": "a"})

	out, err := runCLI(t, "info", "bare", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"hooks": []`) || !strings.Contains(out, `"warnings": []`) {
		t.Errorf("info --json without config lacks empty lists:\n%s", out)
	}
}

func TestNewJSON(t *testing.T) {
	gitEnv(t)
	isolateDataDir(t)
	addTemplate(t, "web", map[string]string{".lancher.yaml": taggedConfig, "index.html": "hi"})
	dest := filepath.Join(t.TempDir(), "app")

	stdout, stderr, err := runCLISplit(t, "new", "web", dest, "--json", "--git", "--hooks")
	if err != nil {
		t.Fatalf("new --json failed: %v\n%s", err, stderr)
	}
	var got struct {
		Template   string
		Path       string
		Git        bool
		Hooks      []string
		KeptConfig bool   `json:"kept_config"`
		NextSteps  string `json:"next_steps"`
	}
	decodeJSON(t, stdout, &got)

	if got.Template != "web" || got.Path != dest || !got.Git || got.KeptConfig {
		t.Errorf("new --json = %+v", got)
	}
	if !slices.Equal(got.Hooks, []string{"echo hook-output"}) {
		t.Errorf("hooks = %v, want the hook that ran", got.Hooks)
	}
	if !strings.HasPrefix(got.NextSteps, "Open index.html") {
		t.Errorf("next_steps = %q", got.NextSteps)
	}
	if !strings.Contains(stderr, "hook-output") || !strings.Contains(stderr, "Project created") {
		t.Errorf("stderr lacks the messages and the hook output:\n%s", stderr)
	}
	assertExists(t, filepath.Join(dest, "index.html"))
	assertExists(t, filepath.Join(dest, ".git"))
}

func TestNewJSONAsksNothing(t *testing.T) {
	isolateDataDir(t)
	addTemplate(t, "web", map[string]string{"lancher.yml": "hooks:\n  - touch ran\n"})

	if _, _, err := runCLISplit(t, "new", "web", "--json"); err == nil || !strings.Contains(err.Error(), "destination is required") {
		t.Errorf("new --json without destination: err = %v", err)
	}

	dest := filepath.Join(t.TempDir(), "app")
	stdout, _, err := runCLISplit(t, "new", "web", dest, "--json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout, `"hooks": []`) || !strings.Contains(stdout, `"git": false`) {
		t.Errorf("new --json without flags = %s, want no hooks and no git", stdout)
	}
	assertMissing(t, filepath.Join(dest, "ran"))
}
