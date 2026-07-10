# Testing policy

## Coverage target

Critical business logic must stay at **80%+ line/statement coverage**.

Critical packages:

```text
./internal/scan
./internal/policy
./internal/action
./internal/config
```

TUI rendering code is intentionally not part of the business-logic coverage gate. Bubble Tea update/view tests can be added later, but cleanup safety should not depend on terminal rendering.

## Required command

```bash
./scripts/test-business-coverage.sh
```

Current result from generated repo:

```text
total: 82.4% of statements
```

## What must be tested

- root discovery ignores missing roots and non-skill directories
- skill metrics count files, bytes, markers, and last modified time
- policy marks stale/bloated skills as candidates
- protected skills cannot be selected for archive/delete
- archive/delete plans reject unsafe operations
- dry-run does not touch filesystem
- archive operation moves/copies full nested skill directories
- config defaults stay conservative

## Suggested CI gate

```bash
coverage=$(go tool cover -func=/tmp/agent-skill-pruner-business.out | awk '/^total:/ {gsub("%", "", $3); print $3}')
awk -v coverage="$coverage" 'BEGIN { exit !(coverage >= 80.0) }'
```
