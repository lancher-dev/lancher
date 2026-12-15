package tests

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type validationJSON struct {
	Path     string
	Valid    bool
	Errors   []string
	Warnings []string
	Hooks    []string
}

// validateJSON runs validate --json on dir and decodes the report.
func validateJSON(t *testing.T, dir string) (validationJSON, error) {
	t.Helper()
	stdout, _, err := runCLISplit(t, "validate", dir, "--json")
	var report validationJSON
	decodeJSON(t, stdout, &report)
	return report, err
}

func TestValidateValidTemplate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "api")
	writeFile(t, filepath.Join(dir, ".lancher.yaml"), "description: API\ntags: [go]\nhooks:\n  - go mod tidy\n")
	writeFile(t, filepath.Join(dir, ".lancherignore"), "*.log\n.git\n")
	writeFile(t, filepath.Join(dir, "debug.log"), "x")
	writeFile(t, filepath.Join(dir, ".git", "HEAD"), "ref: refs/heads/main\n")

	out, err := runCLI(t, "validate", dir)
	if err != nil {
		t.Fatalf("validate failed: %v\n%s", err, out)
	}
	for _, want := range []string{"1. go mod tidy", "Template is valid"} {
		if !strings.Contains(out, want) {
			t.Errorf("validate output lacks %q:\n%s", want, out)
		}
	}

	report, err := validateJSON(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Valid || report.Path != dir || len(report.Errors) != 0 || len(report.Warnings) != 0 {
		t.Errorf("report = %+v, want a valid template without problems", report)
	}
	if !slices.Equal(report.Hooks, []string{"go mod tidy"}) {
		t.Errorf("hooks = %v", report.Hooks)
	}
}

func TestValidateDefaultsToCurrentDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "api")
	writeFile(t, filepath.Join(dir, "main.go"), "package main")
	t.Chdir(dir)

	if out, err := runCLI(t, "validate"); err != nil || !strings.Contains(out, dir) {
		t.Errorf("validate in the current directory = %q, %v", out, err)
	}
}

func TestValidateErrors(t *testing.T) {
	unknown := filepath.Join(t.TempDir(), "api")
	writeFile(t, filepath.Join(unknown, "lancher.yml"), "hook:\n  - ls\n")

	report, err := validateJSON(t, unknown)
	if err == nil || !strings.Contains(err.Error(), "1 errors") {
		t.Errorf("validate of unknown keys: err = %v", err)
	}
	if report.Valid || len(report.Errors) != 1 || !strings.Contains(report.Errors[0], "unknown keys in lancher.yml: hook") {
		t.Errorf("report = %+v, want the unknown key as an error", report)
	}

	invalid := filepath.Join(t.TempDir(), "api")
	writeFile(t, filepath.Join(invalid, ".lancher.yaml"), "hooks: [unclosed\n")
	if report, err := validateJSON(t, invalid); err == nil || report.Valid {
		t.Errorf("validate of invalid YAML = %+v, %v; want an error", report, err)
	}
}

func TestValidateWarnings(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "_starter")
	writeFile(t, filepath.Join(dir, ".lancher.yaml"), "name: a\n")
	writeFile(t, filepath.Join(dir, "lancher.yml"), "name: b\n")
	writeFile(t, filepath.Join(dir, ".lancherignore"), "dist/\n*.md\n")
	writeFile(t, filepath.Join(dir, "README.md"), "x")

	report, err := validateJSON(t, dir)
	if err != nil {
		t.Fatalf("warnings alone should not fail: %v", err)
	}
	if !report.Valid || len(report.Warnings) != 3 {
		t.Fatalf("report = %+v, want 3 warnings", report)
	}
	for i, want := range []string{"several config files", "not a valid template name", `"dist/" matches nothing`} {
		if !strings.Contains(report.Warnings[i], want) {
			t.Errorf("warning %d = %q, want %q", i, report.Warnings[i], want)
		}
	}
}

func TestValidateRejectsMissingDirectory(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	if _, err := runCLI(t, "validate", missing); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("validate of a missing directory: err = %v", err)
	}
}
