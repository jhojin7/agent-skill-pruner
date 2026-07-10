# Architecture

## Packages

| Package | Responsibility |
|---|---|
| `internal/scan` | discover skill dirs, collect metrics, normalize records |
| `internal/policy` | score skills and classify status |
| `internal/action` | create safe archive/delete plans and execute them |
| `internal/config` | defaults and config JSON load/write |
| `internal/tui` | Bubble Tea dashboard and keybindings |
| `cmd/skill-pruner` | CLI flags and application wiring |

## Data flow

```text
roots -> scan.Discover -> []scan.Skill -> policy.EvaluateAll -> []policy.Assessment -> TUI -> action.Plan/Execute
```

## Conservative deletion model

The TUI does not remove files directly from rendering code. User input creates selected `Assessment` records. `action.Plan` enforces protection and delete gating. `action.Execute` then performs filesystem mutation.

Default mutation mode is archive, not delete.

## Why TUI is thin

Bubble Tea is used for dashboard state and keybindings. Cleanup correctness lives outside TUI so it can be tested without terminal emulation. This is why the 80%+ coverage gate targets `scan`, `policy`, `action`, and `config`.
