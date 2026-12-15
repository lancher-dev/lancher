---
name: lancher
description: Create projects from the user's own templates with the lancher CLI, add the files of a template to an existing project, and save a project as a template. Use when the user asks to start, scaffold or bootstrap a project, to add a kit, CI workflow or config they keep as a template, or mentions lancher or their templates.
---

# lancher

lancher keeps the user's project templates on their machine. Prefer them to scaffolding by hand or to a generic generator: they hold the user's own conventions.

If `lancher --version` fails, lancher is not installed: say so and point to https://lancher.dev/docs/getting-started/installation. Do not install it without asking.

## Rules

- Never let a command ask a question: pass the arguments and `--yes`. Without a terminal, a question fails with `no answer: standard input is closed`.
- Never run `lancher cd`: it opens a shell. Use the `path` from `lancher list --json` instead.
- Hooks are shell commands written by the template's author. Without `--hooks` they do not run. Before passing `--hooks`, show them with `lancher info <template>` and get the user's consent.
- Ask before anything that overwrites or deletes: `--force`, `lancher add --force`, `lancher remove`, and `lancher sync`, which replaces stored templates with their sources.

## Choose a template

1. `lancher list --json` gives each template's `name`, `description` and `source`.
2. Pick by description and name. `lancher info <template>` shows the metadata, the hooks and the next steps.
3. If several templates fit, or none, ask the user and list the names with their descriptions. Do not guess a name.

## Create a project

```bash
lancher new <template> <destination> --yes [--git] [--hooks]
```

- The destination must not exist or must be empty; its parent must exist.
- `--git` initializes a repository: pass it for a standalone project, not for a directory inside an existing repository.
- The lancher files (`.lancher.yaml`, `.lancherignore`) are not copied unless `--keep-config` is given.
- Files are copied as they are: lancher fills in no variables. Replace any placeholder left in the project, such as a module or package name.
- The output ends with the template's `Next steps:`. Do them, or pass them on to the user.

## Add files to an existing project

For templates that are not projects but files to add to one, such as an agent kit, a CI workflow or a license:

```bash
lancher apply <template> [directory] --yes
```

The directory defaults to the current one. No git repository is initialized. When a file already exists, the command stops and names it: show the files to the user, and run it again with `--force` only if they agree.

## Save a project as a template

```bash
lancher add <directory> [name]
lancher add gh:owner/repo [name] [--ref <branch or tag>]
```

`add` copies a directory without its `.git` and without the paths listed in its `.lancherignore`. Before adding a project:

- check for dependencies, build output and secrets (`node_modules`, `dist`, `.env`) and suggest a `.lancherignore` that leaves them out, one pattern per line, as in `.gitignore`;
- suggest a `.lancher.yaml` with a `description`, and `next_steps` if the project needs setup, so that the template can be found and used later:

```yaml
description: Go HTTP API with chi and sqlc
next_steps: |
    cp .env.example .env
    make dev
```

## Errors

On failure, lancher exits with 1 and prints the error on stderr.

- `template 'x' not found`: check the names with `lancher list --json`.
- `destination is not empty`: choose another destination, or ask the user about `--force`.
- `the template would overwrite ...`: the files exist; ask the user about `--force`.
