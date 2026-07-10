# TEST_LEDGER

Generated in container for `/mnt/data/agent-skill-pruner`.

## Environment

```text
UTC timestamp: 2026-07-09T15:51:05Z
Local container timestamp: 2026-07-09T15:51:05+0000
Working directory: /mnt/data/agent-skill-pruner
Go version: go version go1.23.2 linux/amd64
GOMOD: /mnt/data/agent-skill-pruner/go.mod
GOPATH: /home/oai/go
GOPROXY: https://proxy.golang.org,direct
```

## Business-logic coverage command

```bash
cd /mnt/data/agent-skill-pruner
go test ./internal/config ./internal/scan ./internal/policy ./internal/action \
  -coverprofile=/tmp/skill-pruner-business.out \
  -covermode=count
go tool cover -func=/tmp/skill-pruner-business.out | tail -n 20
./scripts/test-business-coverage.sh
```

## Business-logic coverage output

```text
ok  	github.com/local/agent-skill-pruner/internal/config	0.015s	coverage: 80.0% of statements
ok  	github.com/local/agent-skill-pruner/internal/scan	0.022s	coverage: 84.3% of statements
ok  	github.com/local/agent-skill-pruner/internal/policy	0.016s	coverage: 89.7% of statements
ok  	github.com/local/agent-skill-pruner/internal/action	0.024s	coverage: 76.2% of statements

github.com/local/agent-skill-pruner/internal/action/action.go:144:	copyDir			77.8%
github.com/local/agent-skill-pruner/internal/action/action.go:172:	copyFile		84.6%
github.com/local/agent-skill-pruner/internal/action/action.go:190:	sanitize		90.0%
github.com/local/agent-skill-pruner/internal/config/config.go:19:	Default			100.0%
github.com/local/agent-skill-pruner/internal/config/config.go:35:	Load			77.8%
github.com/local/agent-skill-pruner/internal/config/config.go:50:	WriteExample		80.0%
github.com/local/agent-skill-pruner/internal/policy/policy.go:41:	DefaultPolicy		100.0%
github.com/local/agent-skill-pruner/internal/policy/policy.go:54:	Evaluate		97.4%
github.com/local/agent-skill-pruner/internal/policy/policy.go:112:	EvaluateAll		70.0%
github.com/local/agent-skill-pruner/internal/policy/policy.go:129:	statusRank		50.0%
github.com/local/agent-skill-pruner/internal/policy/policy.go:144:	isProtected		100.0%
github.com/local/agent-skill-pruner/internal/scan/scan.go:43:	DefaultManifestNames	100.0%
github.com/local/agent-skill-pruner/internal/scan/scan.go:47:	DefaultMarkerNames	100.0%
github.com/local/agent-skill-pruner/internal/scan/scan.go:53:	Discover		83.3%
github.com/local/agent-skill-pruner/internal/scan/scan.go:83:	scanRoot		89.5%
github.com/local/agent-skill-pruner/internal/scan/scan.go:136:	collectMetrics		88.5%
github.com/local/agent-skill-pruner/internal/scan/scan.go:176:	findManifest		100.0%
github.com/local/agent-skill-pruner/internal/scan/scan.go:187:	stableID		100.0%
github.com/local/agent-skill-pruner/internal/scan/scan.go:194:	ExpandPath		50.0%
total:									(statements)		82.4%

ok  	github.com/local/agent-skill-pruner/internal/scan	0.030s	coverage: 84.3% of statements
ok  	github.com/local/agent-skill-pruner/internal/policy	0.021s	coverage: 89.7% of statements
ok  	github.com/local/agent-skill-pruner/internal/action	0.030s	coverage: 76.2% of statements
ok  	github.com/local/agent-skill-pruner/internal/config	0.022s	coverage: 80.0% of statements
business coverage: 82.4%
```

## Full-repo test command

```bash
cd /mnt/data/agent-skill-pruner
go test ./...
```

## Full-repo test output

```text
cmd/skill-pruner/main.go:10:2: missing go.sum entry for module providing package github.com/charmbracelet/bubbletea (imported by github.com/local/agent-skill-pruner/cmd/skill-pruner); to add:
	go get github.com/local/agent-skill-pruner/cmd/skill-pruner
internal/tui/model.go:8:2: missing go.sum entry for module providing package github.com/charmbracelet/lipgloss (imported by github.com/local/agent-skill-pruner/internal/tui); to add:
	go get github.com/local/agent-skill-pruner/internal/tui
```

Exit status: 1.

Reason: full-repo test imports Charmbracelet packages from `cmd/skill-pruner` and `internal/tui`. `go.sum` is absent and dependency download was not possible in this container.

## Dependency fetch attempt

```bash
cd /mnt/data/agent-skill-pruner
go mod tidy
```

Output:

```text
go: downloading github.com/charmbracelet/bubbletea v1.3.10
go: downloading github.com/charmbracelet/lipgloss v1.1.0
go: github.com/local/agent-skill-pruner/cmd/skill-pruner imports
	github.com/charmbracelet/bubbletea: github.com/charmbracelet/bubbletea@v1.3.10: Get "https://proxy.golang.org/github.com/charmbracelet/bubbletea/@v/v1.3.10.zip": dial tcp: lookup proxy.golang.org on 168.63.129.16:53: read udp 172.26.36.26:39613->168.63.129.16:53: read: connection refused
go: github.com/local/agent-skill-pruner/internal/tui imports
	github.com/charmbracelet/lipgloss: github.com/charmbracelet/lipgloss@v1.1.0: Get "https://proxy.golang.org/github.com/charmbracelet/lipgloss/@v/v1.1.0.zip": dial tcp: lookup proxy.golang.org on 168.63.129.16:53: read udp 172.26.36.26:39613->168.63.129.16:53: read: connection refused
```

Exit status: 1.

## Trust boundary

Verified in this environment:

- `internal/config`, `internal/scan`, `internal/policy`, `internal/action` tests pass.
- Combined critical business-logic coverage is `82.4%`.
- Coverage gate script passes.
- README and docs include the 80%+ coverage target.

Not verified in this environment:

- Full `go test ./...` pass.
- Charmbracelet TUI compile/link.
- Interactive TUI behavior.

Required local verification after network access:

```bash
go mod tidy
go test ./...
go run ./cmd/skill-pruner --dry-run
```

---

## Verification rerun — 2026-07-11

Command:

```bash
./scripts/test-business-coverage.sh
```

Output:

```text
ok  github.com/local/agent-skill-pruner/internal/scan    coverage: 82.4% of statements
ok  github.com/local/agent-skill-pruner/internal/policy  coverage: 89.7% of statements
ok  github.com/local/agent-skill-pruner/internal/action  coverage: 76.2% of statements
ok  github.com/local/agent-skill-pruner/internal/config  coverage: 80.0% of statements
business coverage: 81.8%
```

Full `go test ./...`, `go vet ./...`, and the live tmux TUI smoke test pass in
the current environment. See `UI_TEST_LEDGER.md` for the screenshot evidence.
