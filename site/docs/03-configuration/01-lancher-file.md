# .lancher.yaml

The `.lancher.yaml` file is an optional YAML configuration that defines template behavior with metadata (name, description, author, version, tags), post-creation shell commands (hooks) and the next steps to show once a project is created.

## File Format

The configuration uses standard YAML syntax with predefined top-level keys.

```yaml
name: Template Name
description: Brief description
author: Author Name
version: 1.0.0
tags: [tag1, tag2]
hooks:
    - command1
    - command2
next_steps: |
    What to do next
```

The file can be named `.lancher.yaml`, `.lancher.yml`, `lancher.yaml`, or `lancher.yml`. If multiple configuration files exist, a warning is displayed and lancher uses the highest-priority one (`.lancher.yaml` > `.lancher.yml` > `lancher.yaml` > `lancher.yml`). Keys that lancher does not know are reported with a warning. Check a template's configuration with `lancher info <template>`, or a template directory before adding or publishing it with [`lancher validate`](/docs/reference/commands#validate), which treats unknown keys as errors.

## Fields

Each field serves a specific purpose in template configuration. Missing fields are ignored, allowing minimal configurations.

### name

**Type:** `string`
**Optional**

Template display name shown during creation.

```yaml
name: Next.js TypeScript Starter
```

### description

**Type:** `string`
**Optional**

Brief template description.

```yaml
description: Production-ready Next.js with TypeScript and Tailwind
```

### author

**Type:** `string`
**Optional**

Template author or maintainer.

```yaml
author: Development Team <dev@example.com>
```

### version

**Type:** `string`
**Optional**

Template version. Use semantic versioning.

```yaml
version: 2.1.0
```

### tags

**Type:** `array of strings`
**Optional**

Short words that say what the template is for. `list` and `info` show them, and their JSON output includes them, so that people and coding agents can pick a template.

```yaml
tags: [go, api, docker]
```

### hooks

**Type:** `array of strings`
**Optional**

Shell commands executed in the project directory after file copy, requiring user confirmation.

```yaml
hooks:
    - npm install
    - git init
    - chmod +x scripts/setup.sh
```

Commands run one after another with `sh` in the project directory, after a confirmation, and stop at the first failure. See [Hooks](/docs/configuration/hooks).

### next_steps

**Type:** `string`
**Optional**

Text shown once a project is created with `lancher new` or a template is applied with `lancher apply`, after the hooks. It is also part of their `--json` output and of `lancher info`.

```yaml
next_steps: |
    cp .env.example .env
    make dev
```

To leave files out of templates and projects, use a [`.lancherignore`](/docs/configuration/lancher-ignore-file) file.

## Examples

<details>
<summary>Node.js Project</summary>

```yaml
name: Node.js API
description: Express.js REST API with TypeScript
author: API Team
version: 1.0.0
tags: [node, typescript, api]

hooks:
    - npm install
    - npm run build
    - git init

next_steps: |
    npm run dev
```

</details>

<details>
<summary>Python Project</summary>

```yaml
name: Python CLI
description: Python CLI application template
version: 1.0.0

hooks:
    - python3 -m venv venv
    - venv/bin/pip install -r requirements.txt
```

</details>

<details>
<summary>Monorepo</summary>

```yaml
name: Full-Stack Monorepo
description: React + Node.js monorepo with workspaces
version: 2.0.0

hooks:
    - npm install
    - npm run bootstrap
    - npx husky install
```

</details>
