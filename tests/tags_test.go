package tests

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lancher-dev/lancher/internal/config"
)

const taggedConfig = `name: Web Starter
description: Static web starter
tags: [web, html]
hooks:
  - echo hook-output
next_steps: |
  Open index.html
  Deploy with make deploy
`

func TestConfigTags(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".lancher.yaml"), taggedConfig)

	result := config.LoadConfigWithDetails(dir)
	if result.Err != nil {
		t.Fatal(result.Err)
	}
	if len(result.Unknown) != 0 {
		t.Errorf("Unknown = %v, want none", result.Unknown)
	}

	cfg := result.Config
	if !slices.Equal(cfg.Tags, []string{"web", "html"}) {
		t.Errorf("Tags = %v", cfg.Tags)
	}
	if !slices.Contains(cfg.Metadata(), config.Field{Label: "Tags", Value: "web, html"}) {
		t.Errorf("Metadata() = %v, want the tags", cfg.Metadata())
	}
}

func TestListJSONTags(t *testing.T) {
	isolateDataDir(t)
	addTemplate(t, "web", map[string]string{".lancher.yaml": taggedConfig})

	out, err := runCLI(t, "list", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var got []struct{ Tags []string }
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	if len(got) != 1 || !slices.Equal(got[0].Tags, []string{"web", "html"}) {
		t.Errorf("list --json = %+v, want the tags of web", got)
	}
}

func TestInfoShowsTags(t *testing.T) {
	isolateDataDir(t)
	addTemplate(t, "web", map[string]string{".lancher.yaml": taggedConfig})

	out, err := runCLI(t, "info", "web")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Tags: web, html") {
		t.Errorf("info output lacks the tags:\n%s", out)
	}
}
