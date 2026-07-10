# Decision Log

## D-001 — Conservative cleanup semantics

**Decision:** default to dry-run and archive. Hard delete is opt-in.

**Reason:** false-positive cleanup can destroy agent behavior and user-authored skills. Archive preserves recovery path.

## D-002 — Heuristics, not assertion of non-use

**Decision:** label likely cleanup items as `candidate` or `review`; do not state a skill is truly unused.

**Reason:** local directories usually lack trustworthy invocation telemetry. Current evidence is filesystem activity and footprint only.

## D-003 — Config-driven harness roots

**Decision:** normalize every harness into `{harness, path}` roots.

**Reason:** harness layouts vary and change. Core scanner should not depend on vendor-specific internals.

## D-004 — Marker-bearing directories are skills

**Decision:** recursively scan configured roots and treat directories containing a
recognized manifest or marker as skills. Once a marker-bearing directory is
found, its nested assets are kept within that skill.

**Reason:** several installed harnesses group skills below category or hidden
namespace folders. Marker boundaries still prevent arbitrary directories from
becoming cleanup units.

## D-005 — Marker requirement

**Decision:** ignore child dirs with no recognized manifest/marker.

**Reason:** avoids presenting unrelated directories as deletable skills.

## D-006 — Thin TUI

**Decision:** scanning, scoring, and file operations live outside Bubble Tea model.

**Reason:** destructive logic needs high unit-test coverage and should not depend on terminal framework.

## D-007 — 80% critical coverage gate

**Decision:** `scripts/test-business-coverage.sh` fails below 80% aggregate coverage for `config`, `scan`, `policy`, `action`.

**Reason:** these packages determine what gets classified and moved/deleted.

## D-008 — Protected skills

**Decision:** protected names/harnesses are non-selectable.

**Reason:** reduce risk around core/default/system bootstrap skills.

## D-009 — Screenshot provenance

**Decision:** generated fixture screenshots must be labeled as fixtures until a live TUI run is captured.

**Reason:** visual mock/render proof is not execution proof.

## D-010 — Global skill-root coverage

**Decision:** ship current documented global roots for Codex (including its
system, vendor-imported, and plugin cache roots), Claude Code, OpenCode,
Grok, Gemini CLI, GitHub Copilot CLI, and the shared `~/.agents/skills`
convention used by Codex. Keep arbitrary and project-local roots opt-in through
config or `--root`.

**Reason:** these agents use compatible skill marker layouts, including nested
category trees. Missing user-level directories are safely ignored. Explicit
project roots avoid expanding cleanup scope merely because the command is run in
a repository.
