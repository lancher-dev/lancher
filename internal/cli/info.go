package cli

import (
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"

	"github.com/lancher-dev/lancher/internal/config"
	"github.com/lancher-dev/lancher/internal/project"
	"github.com/lancher-dev/lancher/internal/storage"
	"github.com/lancher-dev/lancher/internal/ui"
)

func newInfoCmd() *cobra.Command {
	var asJSON bool

	cmd := &cobra.Command{
		Use:               "info <template>",
		Short:             "Show the source, metadata, hooks and next steps of a template",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeTemplates(true),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInfo(cmd.OutOrStdout(), args[0], asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the template as JSON")
	return cmd
}

// templateDetails is the JSON output of info.
type templateDetails struct {
	templateInfo
	// DisplayName is the name set in the config file.
	DisplayName  string   `json:"display_name,omitempty"`
	Author       string   `json:"author,omitempty"`
	Version      string   `json:"version,omitempty"`
	Hooks        []string `json:"hooks"`
	NextSteps    string   `json:"next_steps,omitempty"`
	ConfigFile   string   `json:"config_file,omitempty"`
	LancherFiles []string `json:"lancher_files"`
	Warnings     []string `json:"warnings"`
}

func runInfo(out io.Writer, name string, asJSON bool) error {
	m, err := storage.LoadManifest()
	if err != nil {
		return err
	}
	entry, ok := m.Templates[name]
	if !ok {
		return fmt.Errorf("template '%s' not found", name)
	}
	path, _ := storage.GetTemplatePath(name)
	result := config.LoadConfigWithDetails(path)

	if asJSON {
		return writeJSON(out, newTemplateDetails(name, path, entry, result))
	}

	fmt.Fprintf(out, "%s%s%s\n", ui.ColorBold, name, ui.ColorReset)
	printField(out, "Path", path)
	printField(out, "Source", sourceLabel(entry))
	if entry.Track != "" {
		printField(out, "Tracks", ui.Clean(entry.Track))
	}
	if entry.Ref != "" {
		printField(out, "Ref", shortRef(entry.Ref, 12))
	}
	printTime(out, "Added", entry.Added)
	printTime(out, "Synced", entry.Synced)
	printMetadata(out, result.Config, name)

	if !result.Config.HasHooks() {
		printField(out, "Hooks", "none")
	} else {
		fmt.Fprintf(out, "    %sHooks:%s\n", ui.ColorGray, ui.ColorReset)
		for i, hook := range result.Config.Hooks {
			fmt.Fprintf(out, "      %d. %s\n", i+1, ui.Clean(hook))
		}
	}

	if result.Config != nil && result.Config.NextSteps != "" {
		fmt.Fprintf(out, "    %sNext steps:%s\n", ui.ColorGray, ui.ColorReset)
		printIndented(out, "      ", result.Config.NextSteps)
	}
	printConfigWarnings(out, result)
	return nil
}

func newTemplateDetails(name, path string, entry storage.Entry, result *config.LoadResult) templateDetails {
	details := templateDetails{
		templateInfo: newTemplateInfo(name, path, entry, result.Config),
		Hooks:        []string{},
		ConfigFile:   result.UsedFile,
		LancherFiles: project.MetaFiles(path),
		Warnings:     configWarnings(result),
	}
	if details.LancherFiles == nil {
		details.LancherFiles = []string{}
	}

	cfg := result.Config
	if cfg == nil {
		return details
	}
	details.DisplayName = cfg.Name
	details.Author = cfg.Author
	details.Version = cfg.Version
	details.NextSteps = cfg.NextSteps
	if cfg.HasHooks() {
		details.Hooks = cfg.Hooks
	}
	return details
}

func printTime(out io.Writer, label string, t time.Time) {
	if !t.IsZero() {
		printField(out, label, t.Local().Format("2006-01-02 15:04"))
	}
}
