# UI Test Ledger

## Result summary

| Check | Result | Evidence |
|---|---|---|
| Responsive `Model.View()` fixture | PASS | `internal/tui/model_test.go` |
| PNG generated from updated fixture | PASS | `screenshots/ui-dashboard-fixture.png` |
| Live Bubble Tea compile | PASS | `go test ./...` |
| Live Bubble Tea launch | PASS | `screenshots/ui-dashboard-live.png` |
| Keyboard interaction test | PASS | agent navigation, protected selection, delete confirmation |
| Archive flow through TUI | NOT RUN | destructive action flow remains manual |

## Dependency attempt

Command:

```bash
go mod tidy
```

Result: failed while downloading `github.com/charmbracelet/bubbletea@v1.3.10` and `github.com/charmbracelet/lipgloss@v1.1.0` because DNS/network access to `proxy.golang.org` was refused.

## Screenshot provenance

`screenshots/ui-dashboard-fixture.png` is generated from the updated dashboard fixture matching the current `Model.View()` layout. The responsive renderer test logs live 80-column and 140-column views for layout review.

The live screenshot is captured from `go run ./cmd/skill-pruner` with temporary fixture roots in dry-run mode. The PNG is rendered from captured terminal text, so its ANSI colors are intentionally omitted while status labels remain visible. The deterministic fixture PNG is retained for layout comparison.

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
