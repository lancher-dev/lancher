package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lancher-dev/lancher/internal/project"
	"github.com/lancher-dev/lancher/internal/ui"
)

func newApplyCmd() *cobra.Command {
	opts := &templateOptions{}

	cmd := &cobra.Command{
		Use:   "apply [template] [directory]",
		Short: "Add the files of a template to an existing directory",
		Long: `Add the files of a template to an existing directory, the current one by
default: an agent kit, a CI workflow, a license.

Without arguments, lancher asks for the template. Before writing, it lists
the files that would be overwritten and asks to go on; with --yes it stops
instead, unless --force is given. Then the files are copied and the hooks run
in the directory. No git repository is initialized.

With --json it asks nothing, as with --yes, and prints the result as JSON on
stdout; the other messages and the output of the hooks go to stderr.`,
		Example: `  lancher apply agent-kit
  lancher apply ci ./my-api --yes
  lancher apply license . --yes --force`,
		Args:              cobra.MaximumNArgs(2),
		ValidArgsFunction: completeTemplates(true),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runApply(cmd, args, opts)
		},
	}

	addTemplateFlags(cmd, opts, "overwrite existing files without asking")
	return cmd
}

type applyResult struct {
	templateResult
	Overwritten []string `json:"overwritten"`
}

func runApply(cmd *cobra.Command, args []string, opts *templateOptions) error {
	if opts.asJSON {
		opts.yes = true
	}
	p := newPlan(cmd, opts.asJSON)

	if err := p.askApply(args, opts); err != nil {
		return err
	}
	if err := p.applyTemplate(); err != nil {
		return err
	}

	if !opts.asJSON {
		return nil
	}
	overwritten := p.overwrite
	if overwritten == nil {
		overwritten = []string{}
	}
	result := applyResult{templateResult: p.result(), Overwritten: overwritten}
	return writeJSON(cmd.OutOrStdout(), result)
}

// askApply resolves the plan of apply from arguments, flags and prompts,
// without touching the directory.
func (p *plan) askApply(args []string, opts *templateOptions) error {
	if err := p.resolveTemplate(args, opts.yes); err != nil {
		return err
	}
	if err := p.resolveApplyDest(args); err != nil {
		return err
	}
	if err := p.loadTemplate(); err != nil {
		return err
	}
	if err := p.askHooks(opts); err != nil {
		return err
	}
	if err := p.askKeepMeta(opts); err != nil {
		return err
	}
	return p.askOverwrite(opts)
}

// resolveApplyDest sets the absolute directory named by the second argument,
// or the current one. It must exist and be outside the template.
func (p *plan) resolveApplyDest(args []string) error {
	dest := "."
	if len(args) > 1 {
		dest = args[1]
	}

	abs, err := filepath.Abs(dest)
	if err != nil {
		return fmt.Errorf("invalid directory path: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("directory not found: %s", abs)
	}
	if !info.IsDir() {
		return fmt.Errorf("not a directory: %s", abs)
	}

	// Copying a template into itself would truncate its files.
	rel, err := filepath.Rel(p.templatePath, abs)
	insideTemplate := err == nil && filepath.IsLocal(rel)
	if insideTemplate {
		return fmt.Errorf("directory is inside the template '%s': %s", p.template, abs)
	}

	p.dest = abs
	return nil
}

// askOverwrite lists the files the template would overwrite and asks to go
// on. With --yes it is an error, unless --force is given.
func (p *plan) askOverwrite(opts *templateOptions) error {
	conflicts, err := project.Conflicts(p.templatePath, p.dest, p.keepMeta)
	if err != nil {
		return fmt.Errorf("failed to compare the template with the directory: %w", err)
	}
	p.overwrite = conflicts
	if len(conflicts) == 0 || opts.force {
		return nil
	}

	if opts.yes {
		return fmt.Errorf("the template would overwrite %s (use --force to overwrite)",
			ui.Clean(strings.Join(conflicts, ", ")))
	}

	fmt.Fprintf(p.out, "\n%sFiles to overwrite:%s\n", ui.ColorCyan+ui.ColorBold, ui.ColorReset)
	for _, rel := range conflicts {
		fmt.Fprintf(p.out, "  %s\n", ui.Clean(rel))
	}
	overwrite, err := ui.PromptConfirmWithDefault("Overwrite them?", false)
	if err != nil {
		return err
	}
	if !overwrite {
		return ui.ErrCancelled
	}
	return nil
}

// applyTemplate copies the template into the directory and runs the hooks.
func (p *plan) applyTemplate() error {
	if err := p.copyTemplate("Applying template..."); err != nil {
		return fmt.Errorf("failed to apply template: %w", err)
	}
	fmt.Fprintf(p.out, "%s✓ Template '%s' applied%s\n", ui.ColorGreen, p.template, ui.ColorReset)
	fmt.Fprintf(p.out, "  %sLocation:%s %s\n", ui.ColorYellow, ui.ColorReset, p.dest)
	if len(p.overwrite) > 0 {
		fmt.Fprintf(p.out, "  %sOverwritten:%s %d files\n", ui.ColorYellow, ui.ColorReset, len(p.overwrite))
	}
	return p.finish()
}
