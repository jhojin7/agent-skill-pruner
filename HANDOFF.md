# Agent Handoff

This file is entrypoint for next agent. Read before changing code.

## Mission

Build a local-first Charmbracelet TUI that scans skill directories used by multiple local agent harnesses, assesses stale/bloated skills conservatively, and lets user archive or explicitly delete selected skills from one dashboard.

## Current state

- Go module: `github.com/local/agent-skill-pruner`
- TUI: Bubble Tea + Lip Gloss
- Business packages: `internal/scan`, `internal/policy`, `internal/action`, `internal/config`
- UI package: `internal/tui`
- CLI: `cmd/skill-pruner`
- Default behavior: dry-run and archive, never destructive by default
- Critical business-logic coverage gate: >=80%
- Last verified business coverage: 82.4%
- Full module build not verified in current container because DNS/network blocked downloads from `proxy.golang.org`; `go.sum` remains absent.

## Required first actions for next agent

1. Run `go mod tidy` on machine with network access; commit generated `go.sum`.
2. Run `go test ./...`.
3. Run `./scripts/test-business-coverage.sh`; keep total >=80%.
4. Run TUI against disposable fixture roots, not real skill dirs.
5. Capture live terminal screenshots and replace clearly labeled fixture screenshot under `screenshots/`.
6. Do not weaken archive/delete safeguards.

## Product decisions already made

- Harness discovery is config-driven. Known defaults are conveniences, not hardcoded truth.
- Skill = immediate child directory under configured root with recognized manifest/marker.
- "Unused" is not claimed as fact. Current policy uses filesystem recency, size, file count, and marker quality as review heuristics.
- Statuses: `candidate`, `review`, `keep`, `protected`.
- Protected items cannot be selected for archive/delete.
- Archive is default cleanup action.
- Hard delete requires both `--allow-delete` and non-dry-run execution (`--apply`).
- Dry-run is default.
- UI layer should remain thin; critical logic belongs in testable stdlib-heavy packages.
- Coverage goal applies to critical business logic, not terminal rendering glue.

## Known gaps

- No real usage telemetry from harnesses. Last-modified time is only a proxy.
- No duplicate-skill/content hash detection.
- No undo index or archive manifest.
- No confirmation modal for delete.
- No filtering/sorting/search in TUI.
- TUI package lacks automated tests because external deps were unavailable in current environment.
- Fixture screenshot is not proof of live Bubble Tea execution.

## Trust boundary

See `TEST_LEDGER.md` and `UI_TEST_LEDGER.md`. Do not report full TUI pass until dependencies are installed and `go test ./...` plus live launch succeed.

## Suggested next milestones

- M1: dependency lock + full green test run
- M2: TUI model tests and snapshot tests
- M3: disposable end-to-end archive test
- M4: usage adapters per harness
- M5: archive manifest + restore command
