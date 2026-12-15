# Coding Agents

lancher ships a skill that teaches coding agents, such as Claude Code, to use your templates: ask the agent to start a project, and it creates it from one of your templates instead of writing it from scratch.

## Install the Skill

In Claude Code, install the lancher plugin from the lancher repository:

```bash
/plugin install lancher --marketplace lancher-dev/lancher
```

On older Claude Code versions, add the marketplace first:

```bash
/plugin marketplace add lancher-dev/lancher
/plugin install lancher@lancher
```

The skill is a single [`SKILL.md`](https://github.com/lancher-dev/lancher/blob/main/plugin/skills/lancher/SKILL.md) file in the [Agent Skills](https://agentskills.io) format. For another agent that reads skills, copy the `plugin/skills/lancher` directory to where it loads them.

## What the Agent Does

- **Start a project**: it reads `lancher list --json`, picks the template by its name and description, and runs `lancher new <template> <destination> --yes`. If several templates fit, or none, it asks you.
- **Add files to a project**: it runs `lancher apply`, for templates that hold an agent kit, a CI workflow or a license.
- **Save a project as a template**: it runs `lancher add`, after suggesting a `.lancherignore` for dependencies, build output and secrets, and a `.lancher.yaml` with a description.

After creating a project, the agent follows the template's [next steps](/docs/configuration/lancher-file#next_steps), or passes them on to you.

## Safety

The skill keeps the agent from changing anything you have not agreed to:

- [Hooks](/docs/configuration/hooks) run only with `--hooks`. The agent shows them with `lancher info` and asks you first.
- The agent asks before `--force`, `lancher remove` and `lancher sync`, which overwrite or delete files.
- It never runs `lancher cd`, which opens a shell.

## Templates That Agents Use Well

- A `description` in [`.lancher.yaml`](/docs/configuration/lancher-file) says what the template is for: the agent picks templates by it.
- `next_steps` says what to do once the project exists, such as copying `.env.example` or running `make dev`.
- lancher copies files as they are and fills in no variables: the agent replaces placeholders, such as a module name, after creating the project.
