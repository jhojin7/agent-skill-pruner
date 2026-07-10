# UI Test Ledger

## Result summary

| Check | Result | Evidence |
|---|---|---|
| Static dashboard layout fixture | PASS | `fixtures/ui-dashboard.txt` |
| PNG generated from fixture | PASS | `screenshots/ui-dashboard-fixture.png` |
| Live Bubble Tea compile and launch | PASS | `scripts/test-ui-tmux.sh` |
| Agent-tab keyboard interaction | PASS | `h/l`, `←/→`, `j/k` assertions in `scripts/test-ui-tmux.sh` |
| Live terminal screenshot | PASS | `screenshots/ui-live-tmux.png` |
| Archive flow through TUI | NOT RUN | destructive flow remains outside this smoke test |

## Live tmux test

Command:

```bash
bash scripts/test-ui-tmux.sh
```

The script builds the real binary, creates disposable Claude and Codex skill
roots, starts the TUI in a 140x36 tmux pane, sends navigation keys, asserts the
active tab and cursor changes, exits with `q`, and renders the captured terminal
screen to a PNG with ImageMagick.

## Screenshot provenance

`screenshots/ui-live-tmux.png` is generated from a live Bubble Tea process run
inside tmux. `fixtures/ui-live-tmux.txt` is the corresponding plain-text pane
capture used by the assertions and kept for review.

The older `screenshots/ui-dashboard-fixture.png` remains a deterministic layout
fixture and is not live execution evidence.

The smoke test intentionally does not archive or delete files. Cleanup actions
remain covered by the business-logic tests and should be exercised separately
against disposable roots before changing this ledger.
