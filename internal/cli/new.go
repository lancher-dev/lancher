package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lancher-dev/lancher/internal/config"
	"github.com/lancher-dev/lancher/internal/project"
	"github.com/lancher-dev/lancher/internal/storage"
	"github.com/lancher-dev/lancher/internal/ui"
)

// templateOptions are the flags that new and apply share.
type templateOptions struct {
	yes        bool
	force      bool
	hooks      bool
	noHooks    bool
	keepConfig bool
	noKeep     bool
	asJSON     bool
}

type newOptions struct {
	templateOptions
	git   bool
	noGit bool
}

func newNewCmd() *cobra.Command {
	opts := &newOptions{}

	cmd := &cobra.Command{
		Use:   "new [template] [destination]",
		Short: "Create a project from a template",
		Long: `Create a project from a template.

Without arguments, lancher asks for the template and the destination, which
defaults to the template name. All questions come first; then the files are
copied, git is initialized and the hooks run, in this order. The template's
next steps are shown at the end.

With --yes it asks nothing: hooks run only with --hooks, git is initialized
only with --git and lancher files are kept only with --keep-config.

With --json it asks nothing, as with --yes, and prints the result as JSON on
stdout; the other messages and the output of the hooks go to stderr.

A destination that is not empty is an error unless --force is given: the
template is then written into it, overwriting files with the same path and
leaving the others alone.`,
		Example: `  lancher new
  lancher new api ./my-api
  lancher new api ./my-api --yes --git --hooks
  lancher new api ./my-api --json --git`,
		Args:              cobra.MaximumNArgs(2),
		ValidArgsFunction: completeTemplates(true),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNew(cmd, args, opts)
		},
	}

	addTemplateFlags(cmd, &opts.templateOptions, "write into a destination that is not empty, overwriting files")
	f := cmd.Flags()
	f.BoolVar(&opts.git, "git", false, "initialize a git repository")
	f.BoolVar(&opts.noGit, "no-git", false, "do not initialize a git repository")
	cmd.MarkFlagsMutuallyExclusive("git", "no-git")
	return cmd
}

// addTemplateFlags registers the flags of templateOptions on cmd.
func addTemplateFlags(cmd *cobra.Command, opts *templateOptions, forceUsage string) {
	f := cmd.Flags()
	f.BoolVarP(&opts.yes, "yes", "y", false, "do not ask anything, use the defaults")
	f.BoolVar(&opts.force, "force", false, forceUsage)
	f.BoolVar(&opts.hooks, "hooks", false, "run the template hooks")
	f.BoolVar(&opts.noHooks, "no-hooks", false, "do not run the template hooks")
	f.BoolVar(&opts.keepConfig, "keep-config", false, "keep lancher config and ignore files in the project")
	f.BoolVar(&opts.noKeep, "no-keep-config", false, "do not copy lancher config and ignore files to the project")
	f.BoolVar(&opts.asJSON, "json", false, "print the result as JSON and ask nothing, as with --yes")
	cmd.MarkFlagsMutuallyExclusive("hooks", "no-hooks")
	cmd.MarkFlagsMutuallyExclusive("keep-config", "no-keep-config")
}

// plan is what new or apply does once every question is answered.
type plan struct {
	template     string
	templatePath string
	config       *config.Config
	dest         string
	hooks        []string
	git          bool
	keepMeta     bool
	// overwrite lists the files of dest that apply overwrites.
	overwrite []string

	// out receives the messages meant for people: with --json it is stderr,
	// so that stdout holds only the JSON.
	out    io.Writer
	asJSON bool
}

func newPlan(cmd *cobra.Command, asJSON bool) *plan {
	if asJSON {
		return &plan{out: cmd.ErrOrStderr(), asJSON: true}
	}
	return &plan{out: cmd.OutOrStdout()}
}

// templateResult is what new and apply print with --json.
type templateResult struct {
	Template   string   `json:"template"`
	Path       string   `json:"path"`
	Hooks      []string `json:"hooks"`
	KeptConfig bool     `json:"kept_config"`
	NextSteps  string   `json:"next_steps,omitempty"`
}

type newResult struct {
	templateResult
	Git bool `json:"git"`
}

func runNew(cmd *cobra.Command, args []string, opts *newOptions) error {
	if opts.asJSON {
		opts.yes = true
	}
	p := newPlan(cmd, opts.asJSON)

	if err := p.askNew(args, opts); err != nil {
		return err
	}
	if err := p.create(); err != nil {
		return err
	}

	if !opts.asJSON {
		return nil
	}
	result := newResult{templateResult: p.result(), Git: p.git}
	return writeJSON(cmd.OutOrStdout(), result)
}

// askNew resolves the plan of new from arguments, flags and prompts, without
// touching the destination.
func (p *plan) askNew(args []string, opts *newOptions) error {
	if err := p.resolveTemplate(args, opts.yes); err != nil {
		return err
	}
	if err := p.resolveNewDest(args, opts.yes, opts.force); err != nil {
		return err
	}
	if err := p.loadTemplate(); err != nil {
		return err
	}
	if err := p.askHooks(&opts.templateOptions); err != nil {
		return err
	}

	git, err := confirm("Initialize git repository?", opts.git, opts.noGit, opts.yes)
	if err != nil {
		return err
	}
	p.git = git

	return p.askKeepMeta(&opts.templateOptions)
}

// loadTemplate reads the template config and shows its warnings and
// metadata.
func (p *plan) loadTemplate() error {
	loaded := config.LoadConfigWithDetails(p.templatePath)
	if loaded.Err != nil {
		return fmt.Errorf("failed to load template config: %w", loaded.Err)
	}
	p.config = loaded.Config

	if len(loaded.Unknown) > 0 {
		fmt.Fprintf(p.out, "%s⚠ Warning: unknown keys in %s: %s%s\n",
			ui.ColorYellow, loaded.UsedFile, ui.Clean(strings.Join(loaded.Unknown, ", ")), ui.ColorReset)
	}
	if len(p.config.Metadata()) > 0 {
		fmt.Fprintf(p.out, "\n%sTemplate Information:%s\n", ui.ColorCyan+ui.ColorBold, ui.ColorReset)
		printMetadata(p.out, p.config, "")
	}
	return nil
}

// confirm returns the answer given by a pair of flags, or asks the question;
// with yes, the answer is no.
func confirm(question string, on, off, yes bool) (bool, error) {
	if on || off || yes {
		return on, nil
	}
	return ui.PromptConfirmWithDefault(question, false)
}

// askHooks lists the hooks and sets the ones to run.
func (p *plan) askHooks(opts *templateOptions) error {
	if !p.config.HasHooks() || opts.noHooks {
		return nil
	}

	hooks := p.config.Hooks
	fmt.Fprintf(p.out, "\n%sHooks found:%s\n", ui.ColorCyan+ui.ColorBold, ui.ColorReset)
	for i, hook := range hooks {
		fmt.Fprintf(p.out, "  %d. %s\n", i+1, ui.Clean(hook))
	}
	if project.InHook() {
		fmt.Fprintf(p.out, "%s⚠ Hooks skipped: lancher is running inside a hook%s\n", ui.ColorYellow, ui.ColorReset)
		return nil
	}

	run, err := confirm("Execute hooks?", opts.hooks, false, opts.yes)
	if err != nil {
		return err
	}
	if run {
		p.hooks = hooks
	}
	return nil
}

// askKeepMeta asks whether the lancher files of the template are copied.
func (p *plan) askKeepMeta(opts *templateOptions) error {
	files := project.MetaFiles(p.templatePath)
	if len(files) == 0 {
		return nil
	}

	if !opts.keepConfig && !opts.noKeep && !opts.yes {
		fmt.Fprintf(p.out, "\n%sLancher files in the template:%s %s\n", ui.ColorCyan+ui.ColorBold, ui.ColorReset, strings.Join(files, ", "))
	}
	keep, err := confirm("Copy them to the project?", opts.keepConfig, opts.noKeep, opts.yes)
	if err != nil {
		return err
	}
	p.keepMeta = keep
	return nil
}

// create copies the template, initializes git and runs the hooks.
func (p *plan) create() error {
	if err := p.copyTemplate("Creating project..."); err != nil {
		return fmt.Errorf("failed to create project: %w", err)
	}
	fmt.Fprintf(p.out, "%s✓ Project created from template '%s'%s\n", ui.ColorGreen, p.template, ui.ColorReset)
	fmt.Fprintf(p.out, "  %sLocation:%s %s\n", ui.ColorYellow, ui.ColorReset, p.dest)

	if p.git {
		if err := p.initGit(); err != nil {
			return err
		}
	}
	return p.finish()
}

// copyTemplate copies the template into the destination, behind a spinner
// unless the result is printed as JSON.
func (p *plan) copyTemplate(msg string) error {
	copyFiles := func() error {
		return project.Copy(p.templatePath, p.dest, p.keepMeta)
	}
	if p.asJSON {
		return copyFiles()
	}
	return ui.Task(msg, false, copyFiles)
}

func (p *plan) initGit() error {
	if _, err := os.Stat(filepath.Join(p.dest, ".git")); err == nil {
		fmt.Fprintf(p.out, "%sGit repository already present%s\n", ui.ColorYellow, ui.ColorReset)
		return nil
	}

	output, err := project.InitGit(p.dest)
	if err != nil {
		return fmt.Errorf("failed to initialize git: %w\n%s", err, strings.TrimSpace(string(output)))
	}
	fmt.Fprintf(p.out, "%s✓ Git repository initialized%s\n", ui.ColorGreen, ui.ColorReset)
	return nil
}

// finish runs the hooks and shows the template's next steps.
func (p *plan) finish() error {
	if len(p.hooks) > 0 {
		err := project.RunHooks(p.hooks, p.dest, p.out, os.Stderr, func(i int) {
			fmt.Fprintf(p.out, "\n%sExecuting hook %d/%d:%s %s\n", ui.ColorCyan, i+1, len(p.hooks), ui.ColorReset, ui.Clean(p.hooks[i]))
		})
		if err != nil {
			return err
		}
		fmt.Fprintf(p.out, "%s✓ All hooks executed successfully%s\n", ui.ColorGreen, ui.ColorReset)
	}

	steps := p.nextSteps()
	if steps != "" {
		fmt.Fprintf(p.out, "\n%sNext steps:%s\n", ui.ColorCyan+ui.ColorBold, ui.ColorReset)
		printIndented(p.out, "  ", steps)
	}
	return nil
}

func (p *plan) nextSteps() string {
	if p.config == nil {
		return ""
	}
	return p.config.NextSteps
}

func (p *plan) result() templateResult {
	hooks := p.hooks
	if hooks == nil {
		hooks = []string{}
	}
	return templateResult{
		Template:   p.template,
		Path:       p.dest,
		Hooks:      hooks,
		KeptConfig: p.keepMeta,
		NextSteps:  p.nextSteps(),
	}
}

// resolveTemplate sets the template named by the first argument, or asks for
// it.
func (p *plan) resolveTemplate(args []string, yes bool) error {
	var name string
	if len(args) > 0 {
		name = args[0]
	} else {
		if yes {
			return errors.New("a template is required with --yes")
		}
		templates, err := storage.ListTemplates()
		if err != nil {
			return fmt.Errorf("failed to list templates: %w", err)
		}
		if len(templates) == 0 {
			return errors.New("no templates found, add one with: lancher add <source>")
		}
		if name, err = ui.Select("Choose a template:", templates); err != nil {
			return err
		}
		fmt.Fprintf(p.out, "%s✓ Template selected:%s %s\n", ui.ColorGreen, ui.ColorReset, name)
	}

	exists, err := storage.TemplateExists(name)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("template '%s' not found", name)
	}

	path, err := storage.GetTemplatePath(name)
	if err != nil {
		return err
	}
	p.template = name
	p.templatePath = path
	return nil
}

// resolveNewDest sets the absolute destination, asking for it if missing,
// and checks that it can be written.
func (p *plan) resolveNewDest(args []string, yes, force bool) error {
	var dest string
	switch {
	case len(args) > 1:
		dest = args[1]
	case yes:
		return errors.New("a destination is required with --yes")
	default:
		var err error
		if dest, err = ui.PromptStringWithDefault("Destination directory:", p.template); err != nil {
			return err
		}
		fmt.Fprintf(p.out, "%s✓ Destination set:%s %s\n", ui.ColorGreen, ui.ColorReset, dest)
	}

	abs, err := filepath.Abs(dest)
	if err != nil {
		return fmt.Errorf("invalid destination path: %w", err)
	}
	if _, err := os.Stat(filepath.Dir(abs)); os.IsNotExist(err) {
		return fmt.Errorf("parent directory does not exist: %s", filepath.Dir(abs))
	}
	if err := checkDest(abs, force); err != nil {
		return err
	}
	p.dest = abs
	return nil
}

// checkDest accepts a missing or empty destination and, with force, one that
// already contains files.
func checkDest(dest string, force bool) error {
	stat, err := os.Stat(dest)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !stat.IsDir() {
		return fmt.Errorf("destination exists and is not a directory: %s", dest)
	}
	entries, err := os.ReadDir(dest)
	if err != nil {
		return fmt.Errorf("failed to read destination directory: %w", err)
	}
	if len(entries) > 0 && !force {
		return fmt.Errorf("destination is not empty: %s (use --force to write into it)", dest)
	}
	return nil
}
