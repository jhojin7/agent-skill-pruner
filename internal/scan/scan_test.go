package scan

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiscoverFindsSkillDirsAndIgnoresNonSkills(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "useful", "SKILL.md"), "# Useful\n")
	mustWrite(t, filepath.Join(root, "useful", "data.txt"), "payload")
	mustWrite(t, filepath.Join(root, "weak", "AGENTS.md"), "agent instructions")
	mustWrite(t, filepath.Join(root, "category", "nested", "SKILL.md"), "# Nested\n")
	mustWrite(t, filepath.Join(root, "not-skill", "notes.txt"), "no markers")
	mustWrite(t, filepath.Join(root, ".hidden", "SKILL.md"), "hidden")

	skills, err := Discover(Options{Roots: []Root{{Harness: "test", Path: root}}})
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}
	if got, want := len(skills), 4; got != want {
		t.Fatalf("len(skills)=%d want %d; skills=%+v", got, want, skills)
	}
	if skills[0].Harness != "test" || skills[0].ID == "" {
		t.Fatalf("unexpected skill metadata: %+v", skills[0])
	}
	for _, skill := range skills {
		if skill.Name == "not-skill" || skill.Name == "category" {
			t.Fatalf("ignored directory returned as skill: %+v", skill)
		}
		if skill.Files == 0 || skill.Bytes == 0 || skill.LastModified.IsZero() {
			t.Fatalf("metrics not populated: %+v", skill)
		}
	}
}

func TestDiscoverFindsSkillsBelowHiddenNamespaces(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, ".system", "skill-creator", "SKILL.md"), "# Skill creator\n")

	skills, err := Discover(Options{Roots: []Root{{Harness: "codex", Path: root}}})
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}
	if len(skills) != 1 || skills[0].Name != "skill-creator" {
		t.Fatalf("skills=%+v want hidden namespace child", skills)
	}
}

func TestDiscoverDoesNotHideNestedSkillsBehindPackageReadme(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "package", "README.md"), "package docs")
	mustWrite(t, filepath.Join(root, "package", "skills", "one", "SKILL.md"), "# One\n")

	skills, err := Discover(Options{Roots: []Root{{Harness: "codex", Path: root}}})
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}
	if len(skills) != 1 || skills[0].Name != "one" {
		t.Fatalf("skills=%+v want nested skill only", skills)
	}
}

func TestDiscoverIgnoresMissingRoots(t *testing.T) {
	skills, err := Discover(Options{Roots: []Root{{Harness: "missing", Path: filepath.Join(t.TempDir(), "none")}}})
	if err != nil {
		t.Fatalf("missing roots should not error: %v", err)
	}
	if len(skills) != 0 {
		t.Fatalf("skills=%+v want empty", skills)
	}
}

func TestCollectMetricsSkipsHeavyDependencyDirs(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "SKILL.md"), "skill")
	mustWrite(t, filepath.Join(root, "node_modules", "pkg", "huge.js"), "ignored")
	mustWrite(t, filepath.Join(root, ".git", "config"), "ignored")

	m, err := collectMetrics(root, DefaultMarkerNames())
	if err != nil {
		t.Fatalf("collectMetrics: %v", err)
	}
	if got, want := m.files, 1; got != want {
		t.Fatalf("files=%d want %d", got, want)
	}
	if len(m.markers) != 1 || m.markers[0] != "SKILL.md" {
		t.Fatalf("markers=%v", m.markers)
	}
}

func TestStableIDIsStableAndHarnessScoped(t *testing.T) {
	p := filepath.Join("tmp", "skill")
	first := stableID("a", p)
	second := stableID("a", p)
	third := stableID("b", p)
	if first != second {
		t.Fatalf("stableID not stable: %s != %s", first, second)
	}
	if first == third {
		t.Fatalf("stableID should include harness")
	}
}

func TestExpandPath(t *testing.T) {
	t.Setenv("ASP_TEST_ROOT", "/tmp/root")
	if got := ExpandPath("$ASP_TEST_ROOT/skills"); got != "/tmp/root/skills" {
		t.Fatalf("ExpandPath env=%q", got)
	}
	if got := ExpandPath("plain/path"); got != "plain/path" {
		t.Fatalf("ExpandPath plain=%q", got)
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
	old := time.Now().Add(-24 * time.Hour)
	_ = os.Chtimes(path, old, old)
}
