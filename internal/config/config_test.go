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
