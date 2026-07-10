#!/usr/bin/env bash
set -euo pipefail

out="${TMPDIR:-/tmp}/agent-skill-pruner-business.out"
packages=(
  ./internal/scan
  ./internal/policy
  ./internal/action
  ./internal/config
)

go test -coverprofile="$out" "${packages[@]}"
coverage="$(go tool cover -func="$out" | awk '/^total:/ {gsub("%", "", $3); print $3}')"
printf 'business coverage: %s%%\n' "$coverage"
awk -v coverage="$coverage" 'BEGIN { if (coverage < 80.0) exit 1 }'
