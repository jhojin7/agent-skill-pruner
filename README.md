# agent-skill-pruner

Charmbracelet TUI for auditing local agent harness skill directories and safely pruning unused/bloated skills.

![agent-skill-pruner modern TUI](screenshots/ui-dashboard-live.png)

The screenshot is captured from a running Bubble Tea process with a temporary fixture root in dry-run mode. The deterministic layout fixture remains available at [`screenshots/ui-dashboard-fixture.png`](screenshots/ui-dashboard-fixture.png).

Default behavior is conservative:

- scan known local harness skill roots
- mark likely cleanup candidates using explainable heuristics
- archive selected skills by default
- run in `--dry-run` mode unless `--apply` is passed
- require `--allow-delete` before hard delete is enabled

## Install

```bash
go install ./cmd/skill-pruner
```

Or run locally:

```bash
go run ./cmd/skill-pruner
```

The TUI uses Charmbracelet Bubble Tea and Lip Gloss. Bubble Tea is Charmbracelet's Go framework for rich terminal UIs based on the Elm Architecture, and Lip Gloss handles terminal styling.

## Usage

```bash
# open dashboard, dry-run archive operations
skill-pruner

# scan one custom harness root
skill-pruner --root hermes:~/.hermes/skills

# scan multiple roots
skill-pruner --root hermes:~/.hermes/skills --root claude:~/.claude/skills

# JSON report, no TUI
skill-pruner --json

# write example config
skill-pruner --init-config ~/.config/agent-skill-pruner/config.json

# actually archive selected skills from TUI
skill-pruner --apply

# allow hard-delete keybinding; still dry-run unless --apply is also set
skill-pruner --allow-delete --apply
```

## TUI controls

| Key | Action |
|---|---|
| `←/h`, `→/l` | switch agent tab; `all` shows every discovered skill |
| `↑/k`, `↓/j` | move cursor |
| `←/h`, `→/l`, `tab` | switch agent tab |
| `space` | select/unselect current skill |
| `enter` | toggle detail pane |
| `a` | archive selected skills |
| `D`, `y/n` | request hard-delete, then confirm/cancel |
| `r` | rescan |
| `q`, `esc`, `ctrl+c` | quit |

## Default skill roots

```text
~/.codex/skills
~/.codex/vendor_imports/skills/skills/.curated
~/.codex/plugins/cache
~/.claude/skills
~/.config/opencode/skills
~/.grok/skills
~/.gemini/skills
~/.copilot/skills
~/.agents/skills
~/.hermes/skills
~/.config/hermes/skills
~/.aider/skills
```

Missing roots are ignored. Use `--root harness:path` or config JSON for other
agents, custom locations, and project-local skill directories. Skill discovery
is recursive, so category folders and hidden namespaces such as Codex's
`.system` are included when they contain a recognized skill marker.

`~/.agents/skills` is the documented global location for Codex and is also a
shared convention supported by several other harnesses. See
[`docs/supported-harnesses.md`](docs/supported-harnesses.md) for the official
source and scope of every default path.

## Cleanup heuristic

A skill is scored from observable local filesystem facts:

| Signal | Default weight |
|---|---:|
| stale filesystem activity, default `>=90d` | 45 |
| large on disk, default `>=512KiB` | 35 |
| many files, default `>=80` | 25 |
| missing canonical `SKILL.md` | 20 |
| weak skill markers | 10 |

Default candidate threshold: `60`.

Status meanings:

- `candidate`: likely safe cleanup candidate; still user-reviewed
- `review`: some bloat/staleness signal, below candidate threshold
- `keep`: recent and small
- `protected`: name/harness matches protected policy; cannot be selected

Important: this tool does not claim real usage telemetry unless your harness writes such data somewhere and you extend scanner/policy. It is a deterministic cleanup dashboard, not omniscient usage tracking.

## Archive behavior

Archive destination defaults to:

```text
~/.local/share/agent-skill-pruner/archive/<timestamp>/<harness>/<skill-name>
```

Hard delete is intentionally gated by both:

```bash
--allow-delete --apply
```

## Config

Create config:

```bash
skill-pruner --init-config ~/.config/agent-skill-pruner/config.json
```

Example:

```json
{
  "roots": [
    { "harness": "codex", "path": "~/.codex/skills" },
    { "harness": "codex", "path": "~/.codex/vendor_imports/skills/skills/.curated" },
    { "harness": "codex", "path": "~/.codex/plugins/cache" },
    { "harness": "claude", "path": "~/.claude/skills" },
    { "harness": "opencode", "path": "~/.config/opencode/skills" },
    { "harness": "grok", "path": "~/.grok/skills" },
    { "harness": "gemini", "path": "~/.gemini/skills" },
    { "harness": "copilot", "path": "~/.copilot/skills" },
    { "harness": "agents", "path": "~/.agents/skills" }
  ],
  "policy": {
    "stale_days": 90,
    "bloat_bytes": 524288,
    "bloat_files": 80,
    "candidate_score": 60,
    "protected_name_globs": ["core", "default", "system", "shared", "common", "base", "bootstrap", "*core*", "*default*", "*system*"],
    "protected_harnesses": []
  },
  "action": {
    "mode": "archive",
    "archive_dir": "~/.local/share/agent-skill-pruner/archive",
    "allow_delete": false,
    "dry_run": true
  }
}
```

## Test coverage target

Critical business logic target: **>=80% coverage**.

Critical packages:

```text
./internal/scan
./internal/policy
./internal/action
./internal/config
```

Current local validation in this generated repo:

```text
total business-logic coverage: 81.8%
```

Run:

```bash
./scripts/test-business-coverage.sh
```

## PR visual verification

Run the live TUI test against disposable skill roots:

```bash
bash scripts/test-ui-tmux.sh
```

The script launches the real Bubble Tea process in tmux, checks agent-tab
navigation with arrows and `h/l`, checks skill navigation with `j/k`, and saves
the live terminal capture as [`screenshots/ui-live-tmux.png`](screenshots/ui-live-tmux.png).
The plain-text capture is also kept at [`fixtures/ui-live-tmux.txt`](fixtures/ui-live-tmux.txt)
for review and debugging.

## Pre-commit coverage gate

Install this repository's versioned Git hooks once per clone:

```bash
./scripts/install-git-hooks.sh
```

The pre-commit hook runs `./scripts/test-business-coverage.sh` and rejects a
commit when the aggregate critical-business coverage is below 80%.

Full `go test ./...` requires module download for Charmbracelet dependencies.

## Scope not covered yet

- harness-specific real usage telemetry
- dependency graph between skills
- Git-aware “last touched” separate from filesystem mtime
- per-harness loaded/disabled config parsing
- undo command in TUI beyond archive restore by moving files back

## Handoff

New agent should start with [`HANDOFF.md`](HANDOFF.md), then read:

- [`docs/decisions.md`](docs/decisions.md)
- [`docs/work-log.md`](docs/work-log.md)
- [`TEST_LEDGER.md`](TEST_LEDGER.md)
- [`UI_TEST_LEDGER.md`](UI_TEST_LEDGER.md)

Visual references: [`screenshots/ui-live-tmux.png`](screenshots/ui-live-tmux.png) is
generated from a live tmux run; [`screenshots/ui-dashboard-fixture.png`](screenshots/ui-dashboard-fixture.png)
is the older deterministic fixture render.
