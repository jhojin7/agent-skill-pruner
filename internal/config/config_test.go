package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultHasConservativeAction(t *testing.T) {
	cfg := Default()
	if len(cfg.Roots) == 0 {
		t.Fatalf("default roots empty")
	}
	if !cfg.Action.DryRun {
		t.Fatalf("default action should be dry-run")
	}
	if cfg.Policy.CandidateScore == 0 {
		t.Fatalf("default policy missing candidate score")
	}
	wantRoots := map[string]bool{
		"codex:~/.codex/skills":                                false,
		"codex:~/.codex/vendor_imports/skills/skills/.curated": false,
		"codex:~/.codex/plugins/cache":                         false,
		"claude:~/.claude/skills":                              false,
		"opencode:~/.config/opencode/skills":                   false,
		"grok:~/.grok/skills":                                  false,
		"gemini:~/.gemini/skills":                              false,
		"copilot:~/.copilot/skills":                            false,
		"agents:~/.agents/skills":                              false,
	}
	seenRoots := map[string]bool{}
	for _, root := range cfg.Roots {
		key := root.Harness + ":" + root.Path
		seenRoots[key] = true
		if _, ok := wantRoots[key]; ok {
			wantRoots[key] = true
		}
	}
	for root, found := range wantRoots {
		if !found {
			t.Errorf("default roots missing %s", root)
		}
	}
	for _, legacy := range []string{
		"claude:~/.config/claude/skills",
		"openai:~/.config/openai/skills",
	} {
		if seenRoots[legacy] {
			t.Errorf("unverified legacy root included: %s", legacy)
		}
	}
}

func TestWriteExampleAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := WriteExample(path); err != nil {
		t.Fatalf("WriteExample: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("example not written: %v", err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.Roots) == 0 || cfg.Policy.StaleDays == 0 {
		t.Fatalf("loaded config incomplete: %+v", cfg)
	}
}

func TestLoadBadJSONReturnsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatalf("bad json should fail")
	}
}
