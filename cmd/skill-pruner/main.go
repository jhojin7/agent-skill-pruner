package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/agent-skill-pruner/internal/action"
	"github.com/local/agent-skill-pruner/internal/config"
	"github.com/local/agent-skill-pruner/internal/policy"
	"github.com/local/agent-skill-pruner/internal/scan"
	"github.com/local/agent-skill-pruner/internal/tui"
)

type rootsFlag []scan.Root

func (r *rootsFlag) String() string { return fmt.Sprint([]scan.Root(*r)) }
func (r *rootsFlag) Set(value string) error {
	parts := strings.SplitN(value, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return fmt.Errorf("root must be harness:path")
	}
	*r = append(*r, scan.Root{Harness: parts[0], Path: parts[1]})
	return nil
}

func main() {
	var cfgPath string
	var roots rootsFlag
	var jsonOut bool
	var initConfig string
	var dryRun bool
	var apply bool
	var allowDelete bool
	var archiveDir string

	flag.StringVar(&cfgPath, "config", "", "path to config JSON")
	flag.Var(&roots, "root", "skill root as harness:path; may be repeated")
	flag.BoolVar(&jsonOut, "json", false, "print JSON assessment and exit")
	flag.StringVar(&initConfig, "init-config", "", "write example config JSON to path and exit")
	flag.BoolVar(&dryRun, "dry-run", true, "plan actions without moving/removing files")
	flag.BoolVar(&apply, "apply", false, "disable dry-run for archive operations")
	flag.BoolVar(&allowDelete, "allow-delete", false, "allow hard delete with D in TUI")
	flag.StringVar(&archiveDir, "archive-dir", "", "archive directory")
	flag.Parse()

	if initConfig != "" {
		if err := config.WriteExample(initConfig); err != nil {
			fatal(err)
		}
		fmt.Println(initConfig)
		return
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		fatal(err)
	}
	if len(roots) > 0 {
		cfg.Roots = roots
	}
	if apply {
		dryRun = false
	}
	cfg.Action.DryRun = dryRun
	cfg.Action.AllowDelete = allowDelete
	cfg.Action.Mode = action.ModeArchive
	if archiveDir != "" {
		cfg.Action.ArchiveDir = archiveDir
	}

	if jsonOut {
		skills, err := scan.Discover(scan.Options{Roots: cfg.Roots})
		if err != nil {
			fatal(err)
		}
		assessments := policy.EvaluateAll(skills, cfg.Policy)
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(assessments); err != nil {
			fatal(err)
		}
		return
	}

	program := tea.NewProgram(tui.New(cfg.Roots, cfg.Policy, cfg.Action), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "skill-pruner:", err)
	os.Exit(1)
}
