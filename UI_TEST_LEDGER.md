# UI Test Ledger

## Result summary

| Check | Result | Evidence |
|---|---|---|
| Static dashboard layout fixture | PASS | `fixtures/ui-dashboard.txt` |
| PNG generated from fixture | PASS | `screenshots/ui-dashboard-fixture.png` |
| Live Bubble Tea compile | NOT RUN | dependencies unavailable |
| Live Bubble Tea launch | NOT RUN | compile blocked |
| Keyboard interaction test | NOT RUN | compile blocked |
| Archive flow through TUI | NOT RUN | compile blocked |

## Dependency attempt

Command:

```bash
go mod tidy
```

Result: failed while downloading `github.com/charmbracelet/bubbletea@v1.3.10` and `github.com/charmbracelet/lipgloss@v1.1.0` because DNS/network access to `proxy.golang.org` was refused.

## Screenshot provenance

`screenshots/ui-dashboard-fixture.png` is generated from deterministic text fixture matching current `Model.View()` row/detail format. It is useful for layout review and future visual regression comparison.

It is **not** a screenshot of a running Bubble Tea process. Replace or supplement it with live terminal captures after dependencies are available.

## Live test recipe

```bash
go mod tidy
go test ./...

fixture_root="$(mktemp -d)"
mkdir -p "$fixture_root/claude/browser-automation"
printf '# Browser automation\n' > "$fixture_root/claude/browser-automation/SKILL.md"
dd if=/dev/zero of="$fixture_root/claude/browser-automation/payload.bin" bs=1024 count=600 2>/dev/null

go run ./cmd/skill-pruner \
  --root "claude:$fixture_root/claude" \
  --dry-run
```

Capture these states:

1. initial list
2. selected candidate
3. details open
4. archive dry-run result
5. protected item selection rejection
