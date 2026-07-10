package action

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/local/agent-skill-pruner/internal/policy"
	"github.com/local/agent-skill-pruner/internal/scan"
)

func TestPlanArchiveUsesSafeTimestampedDestination(t *testing.T) {
	now := time.Date(2026, 7, 10, 12, 30, 0, 0, time.UTC)
	assessment := policy.Assessment{Skill: scan.Skill{Name: "My Skill", Harness: "Hermes Local", Path: "/src"}, SafeToArchive: true}
	op, err := Plan(assessment, Options{Mode: ModeArchive, ArchiveDir: "/archive", Now: now, DryRun: true})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	want := filepath.Join("/archive", "20260710-123000", "hermes-local", "my-skill")
	if op.Destination != want {
		t.Fatalf("destination=%q want %q", op.Destination, want)
	}
	if !op.DryRun || op.Mode != ModeArchive {
		t.Fatalf("unexpected op: %+v", op)
	}
}

func TestPlanRejectsProtectedAndUnsafeDelete(t *testing.T) {
	protected := policy.Assessment{Skill: scan.Skill{Name: "core", Path: "/src"}, SafeToArchive: false}
	if _, err := Plan(protected, Options{Mode: ModeArchive}); err == nil {
		t.Fatalf("protected plan should fail")
	}
	assessment := policy.Assessment{Skill: scan.Skill{Name: "normal", Path: "/src"}, SafeToArchive: true}
	if _, err := Plan(assessment, Options{Mode: ModeDelete}); err == nil {
		t.Fatalf("delete without AllowDelete should fail")
	}
}

func TestExecuteDryRunDoesNotTouchSource(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "skill")
	mustWrite(t, filepath.Join(src, "SKILL.md"), "skill")
	res, err := Execute(Operation{Mode: ModeArchive, Source: src, Destination: filepath.Join(root, "archive", "skill"), DryRun: true})
	if err != nil {
		t.Fatalf("Execute dry run: %v", err)
	}
	if !res.Skipped {
		t.Fatalf("dry run should be skipped: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(src, "SKILL.md")); err != nil {
		t.Fatalf("source touched during dry run: %v", err)
	}
}

func TestExecuteArchiveMovesDirectory(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "skill")
	dst := filepath.Join(root, "archive", "skill")
	mustWrite(t, filepath.Join(src, "SKILL.md"), "skill")
	mustWrite(t, filepath.Join(src, "nested", "file.txt"), "payload")
	res, err := Execute(Operation{Mode: ModeArchive, Source: src, Destination: dst})
	if err != nil {
		t.Fatalf("Execute archive: %v", err)
	}
	if res.Message != "archived" {
		t.Fatalf("message=%q", res.Message)
	}
	if _, err := os.Stat(filepath.Join(dst, "nested", "file.txt")); err != nil {
		t.Fatalf("destination missing file: %v", err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatalf("source still exists or unexpected error: %v", err)
	}
}

func TestExecuteDeleteRemovesDirectory(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "skill")
	mustWrite(t, filepath.Join(src, "SKILL.md"), "skill")
	_, err := Execute(Operation{Mode: ModeDelete, Source: src})
	if err != nil {
		t.Fatalf("Execute delete: %v", err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatalf("source still exists or unexpected error: %v", err)
	}
}

func TestExecuteManyAggregatesPlanErrors(t *testing.T) {
	items := []policy.Assessment{
		{Skill: scan.Skill{Name: "protected"}, SafeToArchive: false},
	}
	_, err := ExecuteMany(items, Options{Mode: ModeArchive})
	if err == nil {
		t.Fatalf("expected aggregate error")
	}
}

func mustWrite(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDefaultArchiveDirExpandsHomeLikePath(t *testing.T) {
	if got := DefaultArchiveDir(); got == "" || got[0] == '~' {
		t.Fatalf("DefaultArchiveDir not expanded: %q", got)
	}
}

func TestCopyDirCopiesNestedFiles(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src")
	dst := filepath.Join(root, "dst")
	mustWrite(t, filepath.Join(src, "a", "b.txt"), "payload")
	if err := copyDir(src, dst); err != nil {
		t.Fatalf("copyDir: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dst, "a", "b.txt"))
	if err != nil {
		t.Fatalf("read copied file: %v", err)
	}
	if string(data) != "payload" {
		t.Fatalf("copied data=%q", string(data))
	}
}

func TestCopyDirRejectsFileSource(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "file.txt")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copyDir(src, filepath.Join(root, "dst")); err == nil {
		t.Fatalf("file source should fail")
	}
}

func TestCopyFileRejectsExistingDestination(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src.txt")
	dst := filepath.Join(root, "dst.txt")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte("already"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(src, dst, 0o644); err == nil {
		t.Fatalf("existing destination should fail due O_EXCL")
	}
}
