package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lancher-dev/lancher/internal/config"
	"github.com/lancher-dev/lancher/internal/fileutil"
	"github.com/lancher-dev/lancher/internal/storage"
	"github.com/lancher-dev/lancher/internal/ui"
)

func newValidateCmd() *cobra.Command {
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "validate [path]",
		Short: "Check a template directory before adding or publishing it",
		Long: `Check a template directory, the current one by default, for what add and new
would hit, and list the hooks that new would run.

Errors: a config file that cannot be read or parsed, and keys that lancher
does not know. Warnings: several config files, a directory name that is not a
valid template name, and .lancherignore patterns that match nothing.

lancher exits with 1 when it finds errors, so validate can run in CI.`,
		Example: `  lancher validate
  lancher validate ./api-template --json`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := "."
			if len(args) > 0 {
				dir = args[0]
			}
			return runValidate(cmd.OutOrStdout(), dir, asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the report as JSON")
	return cmd
}

// validationReport is what validate finds in a template directory.
type validationReport struct {
	Path     string   `json:"path"`
	Valid    bool     `json:"valid"`
	Errors   []string `json:"errors"`
	Warnings []string `json:"warnings"`
	Hooks    []string `json:"hooks"`
}

func runValidate(out io.Writer, dir string, asJSON bool) error {
	report, err := validateTemplate(dir)
	if err != nil {
		return err
	}

	if asJSON {
		if err := writeJSON(out, report); err != nil {
			return err
		}
	} else {
		printValidationReport(out, report)
	}

	if !report.Valid {
		return fmt.Errorf("%d errors found in %s", len(report.Errors), report.Path)
	}
	return nil
}

// validateTemplate checks the template in dir. It fails only when dir is
// not a directory; the problems of the template are in the report.
func validateTemplate(dir string) (validationReport, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return validationReport{}, fmt.Errorf("invalid path '%s': %w", dir, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return validationReport{}, fmt.Errorf("directory not found: '%s'", abs)
	}
	if !info.IsDir() {
		return validationReport{}, fmt.Errorf("not a directory: '%s'", abs)
	}

	report := validationReport{
		Path:     abs,
		Errors:   []string{},
		Warnings: []string{},
		Hooks:    []string{},
	}

	loaded := config.LoadConfigWithDetails(abs)
	if loaded.Err != nil {
		report.Errors = append(report.Errors, loaded.Err.Error())
	}
	if len(loaded.Unknown) > 0 {
		report.Errors = append(report.Errors,
			fmt.Sprintf("unknown keys in %s: %s", loaded.UsedFile, strings.Join(loaded.Unknown, ", ")))
	}
	if len(loaded.FoundFiles) > 1 {
		report.Warnings = append(report.Warnings,
			fmt.Sprintf("several config files (%s): lancher uses %s", strings.Join(loaded.FoundFiles, ", "), loaded.UsedFile))
	}
	if loaded.Config.HasHooks() {
		report.Hooks = loaded.Config.Hooks
	}

	if err := storage.ValidateName(filepath.Base(abs)); err != nil {
		report.Warnings = append(report.Warnings,
			fmt.Sprintf("the directory name is not a valid template name: give one to lancher add (%v)", err))
	}

	unused, err := fileutil.UnusedIgnorePatterns(abs)
	if err != nil {
		return validationReport{}, fmt.Errorf("failed to read the template: %w", err)
	}
	for _, pattern := range unused {
		report.Warnings = append(report.Warnings,
			fmt.Sprintf("%s pattern %q matches nothing", fileutil.IgnoreFileName, pattern))
	}

	report.Valid = len(report.Errors) == 0
	return report, nil
}

func printValidationReport(out io.Writer, report validationReport) {
	fmt.Fprintf(out, "%s%s%s\n", ui.ColorBold, report.Path, ui.ColorReset)
	for _, problem := range report.Errors {
		fmt.Fprintf(out, "  %s✗ %s%s\n", ui.ColorRed, ui.Clean(problem), ui.ColorReset)
	}
	for _, problem := range report.Warnings {
		fmt.Fprintf(out, "  %s⚠ %s%s\n", ui.ColorYellow, ui.Clean(problem), ui.ColorReset)
	}

	if len(report.Hooks) > 0 {
		fmt.Fprintf(out, "  %sHooks that new would run, after confirmation:%s\n", ui.ColorCyan, ui.ColorReset)
		for i, hook := range report.Hooks {
			fmt.Fprintf(out, "    %d. %s\n", i+1, ui.Clean(hook))
		}
	}

	if report.Valid {
		fmt.Fprintf(out, "%s✓ Template is valid%s\n", ui.ColorGreen, ui.ColorReset)
	}
}
