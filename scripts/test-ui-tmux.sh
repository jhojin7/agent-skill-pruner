#!/usr/bin/env bash

set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
fixture_root="$(mktemp -d "${TMPDIR:-/tmp}/skill-pruner-ui.XXXXXX")"
session="skill-pruner-ui-$$"
capture_path="$repo_root/fixtures/ui-live-tmux.txt"
screenshot_path="$repo_root/screenshots/ui-live-tmux.png"
tmux_cmd=(env -u TMUX tmux)

cleanup() {
	"${tmux_cmd[@]}" kill-session -t "$session" 2>/dev/null || true
	rm -rf "$fixture_root"
}
trap cleanup EXIT

mkdir -p "$repo_root/fixtures" "$repo_root/screenshots"

write_skill() {
	local root="$1"
	local name="$2"
	mkdir -p "$root/$name"
	printf '# %s\n\nA disposable UI test skill.\n' "$name" > "$root/$name/SKILL.md"
}

write_skill "$fixture_root/claude" "claude-browser"
write_skill "$fixture_root/claude" "claude-research"
write_skill "$fixture_root/codex" "codex-alpha"
write_skill "$fixture_root/codex" "codex-beta"
write_skill "$fixture_root/codex" "codex-gamma"
write_skill "$fixture_root/codex" "codex-delta"

binary="$fixture_root/skill-pruner"
go build -o "$binary" ./cmd/skill-pruner

"${tmux_cmd[@]}" new-session \
	-d \
	-s "$session" \
	-x 140 \
	-y 36 \
	-c "$repo_root" \
	"$binary --root claude:$fixture_root/claude --root codex:$fixture_root/codex --dry-run"

capture() {
	"${tmux_cmd[@]}" capture-pane -p -t "$session"
}

assert_contains() {
	local text="$1"
	local pattern="$2"
	if ! printf '%s\n' "$text" | rg -q -- "$pattern"; then
		echo "UI assertion failed: $pattern" >&2
		printf '%s\n' "$text" >&2
		exit 1
	fi
}

wait_for_text() {
	local pattern="$1"
	local attempt
	for attempt in $(seq 1 80); do
		if capture | rg -q -- "$pattern"; then
			return 0
		fi
		sleep 0.1
	done
	echo "Timed out waiting for UI text: $pattern" >&2
	capture >&2
	exit 1
}

wait_for_text 'agent-skill-pruner'
initial="$(capture)"
assert_contains "$initial" 'agents:.*\[all\([0-9]+\)'
assert_contains "$initial" '←/h →/l agents'
assert_contains "$initial" 'codex-alpha'
printf '%s\n' "$initial" > "$capture_path"

# Test both arrow navigation and the h/l aliases.
"${tmux_cmd[@]}" send-keys -t "$session" Right
sleep 0.2
claude_tab="$(capture)"
assert_contains "$claude_tab" 'agents:.*\[claude\([0-9]+\)'

"${tmux_cmd[@]}" send-keys -t "$session" l
sleep 0.2
codex_tab="$(capture)"
assert_contains "$codex_tab" 'agents:.*\[codex\([0-9]+\)'

"${tmux_cmd[@]}" send-keys -t "$session" h
sleep 0.2
assert_contains "$(capture)" 'agents:.*\[claude\([0-9]+\)'

"${tmux_cmd[@]}" send-keys -t "$session" Left
sleep 0.2
assert_contains "$(capture)" 'agents:.*\[all\([0-9]+\)'

# Return to the Codex tab and verify j/k move through its skills.
"${tmux_cmd[@]}" send-keys -t "$session" Right
"${tmux_cmd[@]}" send-keys -t "$session" Right
sleep 0.2
"${tmux_cmd[@]}" send-keys -t "$session" j
sleep 0.2
assert_contains "$(capture)" '^>.*codex-beta'
"${tmux_cmd[@]}" send-keys -t "$session" k
sleep 0.2
assert_contains "$(capture)" '^>.*codex-alpha'

"${tmux_cmd[@]}" send-keys -t "$session" q
for attempt in $(seq 1 40); do
	if ! "${tmux_cmd[@]}" has-session -t "$session" 2>/dev/null; then
		break
	fi
	sleep 0.1
done
if "${tmux_cmd[@]}" has-session -t "$session" 2>/dev/null; then
	echo "TUI did not exit after q" >&2
	capture >&2
	exit 1
fi

image_tool="${SCREENSHOT_TOOL:-}"
if [[ -z "$image_tool" ]]; then
	if command -v magick >/dev/null 2>&1; then
		image_tool="magick"
	elif command -v convert >/dev/null 2>&1; then
		image_tool="convert"
	fi
fi
if [[ -z "$image_tool" ]]; then
	echo "UI test passed, but screenshot generation requires ImageMagick (magick or convert)." >&2
	exit 1
fi

font_path="${SCREENSHOT_FONT:-}"
if [[ -z "$font_path" ]]; then
	for candidate in \
		/System/Library/Fonts/SFNSMono.ttf \
		/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf \
		/usr/share/fonts/truetype/liberation2/LiberationMono-Regular.ttf; do
		if [[ -f "$candidate" ]]; then
			font_path="$candidate"
			break
		fi
	done
fi
font_args=()
if [[ -n "$font_path" ]]; then
	font_args=(-font "$font_path")
fi

"$image_tool" \
	-background '#1f2430' \
	-fill '#e6edf3' \
	-pointsize 16 \
	"${font_args[@]}" \
	"label:@$capture_path" \
	-bordercolor '#141820' \
	-border 28 \
	"$screenshot_path"

echo "PASS: live Bubble Tea tmux UI test"
echo "capture: $capture_path"
echo "screenshot: $screenshot_path"
