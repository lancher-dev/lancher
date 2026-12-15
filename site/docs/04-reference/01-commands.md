# Commands

Every command has a `--help` with its usage, flags and examples. Coming from v0.3? See the [conversion table](/docs/getting-started/upgrade#upgrading-from-v03).

## Global Flags

- `--verbose` - Show the output of git instead of a spinner
- `-v, --version` - Show the version
- `-h, --help` - Show help for any command

## Exit Codes

| Code  | Meaning                                                     |
| ----- | ----------------------------------------------------------- |
| `0`   | Success                                                     |
| `1`   | Error, printed on stderr; for `validate`, errors were found |
| `130` | A question was cancelled                                    |

## JSON Output

`list`, `info`, `new`, `apply` and `validate` take `--json`, for scripts and coding agents: they print JSON on stdout and nothing else. With `new` and `apply`, `--json` also asks nothing, as `--yes` does, and the other messages and the output of the hooks go to stderr.

## `new`

Create a project from a template.

```bash
lancher new [template] [destination] [flags]
```

Without arguments, lancher asks for the template and the destination, which defaults to the template name. All questions come first; then the files are copied, git is initialized and the hooks run, in this order. The template's next steps are shown at the end. See [Creating Projects](/docs/usage/creating-projects).

**Flags:**

- `-y, --yes` - Do not ask anything, use the defaults: hooks run only with `--hooks`, git is initialized only with `--git` and lancher files are kept only with `--keep-config`
- `--force` - Write into a destination that is not empty, overwriting files
- `--git`, `--no-git` - Initialize a git repository, or not
- `--hooks`, `--no-hooks` - Run the template hooks, or not
- `--keep-config`, `--no-keep-config` - Copy lancher config and ignore files to the project, or not
- `--json` - Print the result as JSON and ask nothing, as with `--yes`

**Examples:**

```bash
lancher new
lancher new api ./my-api
lancher new api ./my-api --yes --git --hooks
lancher new api ./my-api --json --git
```

With `--json`:

```json
{
    "template": "api",
    "path": "/home/me/my-api",
    "hooks": [],
    "kept_config": false,
    "next_steps": "make dev",
    "git": true
}
```

## `apply`

Add the files of a template to an existing directory, the current one by default: an agent kit, a CI workflow, a license.

```bash
lancher apply [template] [directory] [flags]
```

Before writing, lancher lists the files that would be overwritten and asks to go on; with `--yes` it stops instead, unless `--force` is given. Then the files are copied and the hooks run in the directory. No git repository is initialized. See [Add Files to a Project](/docs/usage/creating-projects#add-files-to-a-project).

**Flags:**

- `-y, --yes` - Do not ask anything, use the defaults
- `--force` - Overwrite existing files without asking
- `--hooks`, `--no-hooks` - Run the template hooks, or not
- `--keep-config`, `--no-keep-config` - Copy lancher config and ignore files to the directory, or not
- `--json` - Print the result as JSON and ask nothing, as with `--yes`; it adds `overwritten`, the files that were overwritten

**Examples:**

```bash
lancher apply agent-kit
lancher apply ci ./my-api --yes
lancher apply license . --yes --force
```

## `add`

Add a template from a directory, ZIP file or git repository.

```bash
lancher add [source] [name] [flags]
```

Sources: a local path, a `.zip` file, a git URL (HTTPS or SSH), `gh:owner/repo` or `gl:owner/repo`. The name defaults to the repository, directory or ZIP name. Without arguments, lancher asks for the source and the name. See [Managing Templates](/docs/usage/templates#add-templates).

**Flags:**

- `--force` - Replace an existing template with the same name
- `--ref <branch or tag>` - Fetch a git template from this branch or tag instead of the default branch; `sync` fetches the same ref

**Examples:**

```bash
lancher add ~/projects/api-base
lancher add gh:owner/repo my-template
lancher add gh:owner/repo --ref v2
lancher add ./starter.zip --force
```

## `list`

List installed templates with their path, source and metadata.

```bash
lancher list [flags]
lancher ls [flags]
```

**Flags:**

- `--json` - Print templates as JSON: name, path, description, tags and the [manifest](/docs/reference/storage#manifest) entry

## `info`

Show the path, source, tracked ref, git commit, dates, metadata, hooks and next steps of a template.

```bash
lancher info <template> [flags]
```

**Flags:**

- `--json` - Print the template as JSON, with its hooks, next steps, lancher files and config warnings

## `validate`

Check a template directory, the current one by default, before adding or publishing it, and list the hooks that `new` would run.

```bash
lancher validate [path] [flags]
```

- Errors: a config file that cannot be read or parsed, and keys that lancher does not know.
- Warnings: several config files, a directory name that is not a valid template name, and `.lancherignore` patterns that match nothing.

lancher exits with 1 when it finds errors, so `validate` can run in CI.

**Flags:**

- `--json` - Print the report as JSON: `path`, `valid`, `errors`, `warnings` and `hooks`

## `sync`

Fetch templates again from their sources and replace them. A template is replaced only if the fetch succeeds. Without arguments, lancher syncs every template.

```bash
lancher sync [template...]
```

Templates with an unknown or missing source are skipped with a warning. See [Sync Templates](/docs/usage/templates#sync-templates).

## `remove`

Remove one or more templates. Without arguments, lancher asks which ones to remove.

```bash
lancher remove [name...]
lancher rm [name...]
```

## `cd`

Open a shell in the templates directory, or in the directory of a template. Exit the shell to return. The shell gets `LANCHER_CD` set to its directory.

```bash
lancher cd [template]
```

## `completion`

Generate the shell completion script. Package managers and the install script set it up for you; see [Shell Completion](/docs/getting-started/installation#shell-completion).

```bash
lancher completion bash
lancher completion zsh
lancher completion fish
lancher completion powershell
```
