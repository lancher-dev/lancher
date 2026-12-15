package cli

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lancher-dev/lancher/internal/config"
	"github.com/lancher-dev/lancher/internal/storage"
	"github.com/lancher-dev/lancher/internal/ui"
)

// templateInfo is a template in the JSON output of list and info.
type templateInfo struct {
	Name        string   `json:"name"`
	Path        string   `json:"path"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	storage.Entry
}

// newTemplateInfo describes a template; cfg may be nil.
func newTemplateInfo(name, path string, entry storage.Entry, cfg *config.Config) templateInfo {
	info := templateInfo{Name: name, Path: path, Entry: entry}
	if cfg != nil {
		info.Description = cfg.Description
		info.Tags = cfg.Tags
	}
	return info
}

func newListCmd() *cobra.Command {
	var asJSON bool

	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List installed templates",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := storage.LoadManifest()
			if err != nil {
				return err
			}
			if asJSON {
				return printListJSON(cmd.OutOrStdout(), m)
			}
			printList(cmd.OutOrStdout(), m)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print templates as JSON")
	return cmd
}

func printListJSON(out io.Writer, m *storage.Manifest) error {
	names := slices.Sorted(maps.Keys(m.Templates))
	infos := make([]templateInfo, 0, len(names))
	for _, name := range names {
		path, err := storage.GetTemplatePath(name)
		if err != nil {
			return err
		}
		// A config that cannot be read leaves out the description and
		// tags; list and info show the error.
		cfg, _ := config.LoadConfig(path)
		infos = append(infos, newTemplateInfo(name, path, m.Templates[name], cfg))
	}
	return writeJSON(out, infos)
}

func printList(out io.Writer, m *storage.Manifest) {
	templates := slices.Sorted(maps.Keys(m.Templates))
	if len(templates) == 0 {
		fmt.Fprintf(out, "%sNo templates found.%s\n", ui.ColorYellow, ui.ColorReset)
		fmt.Fprintf(out, "Add a template with: %slancher add <source>%s\n", ui.ColorCyan, ui.ColorReset)
		return
	}

	fmt.Fprintf(out, "%sAvailable Templates:%s\n\n", ui.ColorBold, ui.ColorReset)
	for i, name := range templates {
		path, _ := storage.GetTemplatePath(name)
		result := config.LoadConfigWithDetails(path)

		fmt.Fprintf(out, "  %s•%s %s%s%s\n", ui.ColorGreen, ui.ColorReset, ui.ColorBold, name, ui.ColorReset)
		printField(out, "Path", path)
		printField(out, "Source", sourceLabel(m.Templates[name]))
		printMetadata(out, result.Config, name)
		printConfigWarnings(out, result)
		if i < len(templates)-1 {
			fmt.Fprintln(out)
		}
	}
}

// configWarnings returns the problems found while loading a template
// config.
func configWarnings(result *config.LoadResult) []string {
	warnings := []string{}
	if result.Err != nil {
		warnings = append(warnings, result.Err.Error())
	}
	if len(result.Unknown) > 0 {
		warnings = append(warnings, fmt.Sprintf("unknown keys in %s: %s", result.UsedFile, strings.Join(result.Unknown, ", ")))
	}
	if len(result.FoundFiles) > 1 {
		warnings = append(warnings, fmt.Sprintf("Multiple config files found (%v). Using %s", result.FoundFiles, result.UsedFile))
	}
	return warnings
}

// printConfigWarnings prints the problems found while loading a template
// config.
func printConfigWarnings(out io.Writer, result *config.LoadResult) {
	for _, warning := range configWarnings(result) {
		fmt.Fprintf(out, "    %s⚠ Warning: %s%s\n", ui.ColorYellow, ui.Clean(warning), ui.ColorReset)
	}
}

// printMetadata prints the metadata of cfg, leaving out a name equal to
// skipName.
func printMetadata(out io.Writer, cfg *config.Config, skipName string) {
	for _, f := range cfg.Metadata() {
		if f.Label != "Name" || f.Value != skipName {
			fmt.Fprintf(out, "    %s%s:%s %s\n", ui.ColorGray, f.Label, ui.ColorReset, ui.Clean(f.Value))
		}
	}
}

func sourceLabel(entry storage.Entry) string {
	if !entry.Known() {
		return string(storage.UnknownKind)
	}
	return fmt.Sprintf("%s (%s)", ui.Clean(entry.Source), entry.Kind)
}

func printField(out io.Writer, label, value string) {
	fmt.Fprintf(out, "    %s%s:%s %s\n", ui.ColorGray, label, ui.ColorReset, value)
}

// printIndented prints each line of text, read from a template, after
// indent.
func printIndented(out io.Writer, indent, text string) {
	for _, line := range strings.Split(text, "\n") {
		fmt.Fprintf(out, "%s%s\n", indent, ui.Clean(line))
	}
}
