package config

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/local/agent-skill-pruner/internal/action"
	"github.com/local/agent-skill-pruner/internal/policy"
	"github.com/local/agent-skill-pruner/internal/scan"
)

type Config struct {
	Roots  []scan.Root    `json:"roots"`
	Policy policy.Policy  `json:"policy"`
	Action action.Options `json:"action"`
}

func Default() Config {
	return Config{
		Roots: []scan.Root{
			{Harness: "codex", Path: "~/.codex/skills"},
			{Harness: "claude", Path: "~/.claude/skills"},
			{Harness: "opencode", Path: "~/.config/opencode/skills"},
			{Harness: "grok", Path: "~/.grok/skills"},
			{Harness: "gemini", Path: "~/.gemini/skills"},
			{Harness: "copilot", Path: "~/.copilot/skills"},
			{Harness: "agents", Path: "~/.agents/skills"},
			// Retain older/alternative layouts that may exist on an established machine.
			{Harness: "claude", Path: "~/.config/claude/skills"},
			{Harness: "openai", Path: "~/.config/openai/skills"},
			{Harness: "hermes", Path: "~/.hermes/skills"},
			{Harness: "hermes", Path: "~/.config/hermes/skills"},
			{Harness: "aider", Path: "~/.aider/skills"},
		},
		Policy: policy.DefaultPolicy(),
		Action: action.Options{Mode: action.ModeArchive, ArchiveDir: action.DefaultArchiveDir(), DryRun: true},
	}
}

func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		return cfg, nil
	}
	data, err := os.ReadFile(scan.ExpandPath(path))
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config json: %w", err)
	}
	return cfg, nil
}

func WriteExample(path string) error {
	cfg := Default()
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(scan.ExpandPath(path), append(data, '\n'), 0o644)
}
