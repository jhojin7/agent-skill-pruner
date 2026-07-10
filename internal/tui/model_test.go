package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/agent-skill-pruner/internal/action"
	"github.com/local/agent-skill-pruner/internal/policy"
	"github.com/local/agent-skill-pruner/internal/scan"
)

func TestViewResponsiveFixture(t *testing.T) {
	model := New(nil, policy.DefaultPolicy(), action.Options{DryRun: true})
	model.items = dashboardFixture()
	model.scanState = "ready"
	model.message = "scanned 8 skills"
	model.selected["browser"] = struct{}{}
	model.selected["research"] = struct{}{}

	model.width, model.height = 80, 24
	narrow := model.View()
	for _, want := range []string{"agent-skill-pruner", "READY", "2 SELECTED", "PROTECTED", "AGENTS", "DETAIL", "SIZE", "browser-automation"} {
		if !strings.Contains(narrow, want) {
			t.Fatalf("narrow view missing %q:\n%s", want, narrow)
		}
	}

	model.width, model.height = 140, 30
	wide := model.View()
	if !strings.Contains(wide, "SKILL LIST") || !strings.Contains(wide, "DETAIL") {
		t.Fatalf("wide view did not render both panels:\n%s", wide)
	}
	t.Logf("80-column fixture preview:\n%s", narrow)
	t.Logf("140-column fixture preview:\n%s", wide)
}

func TestProtectedSelectionAndDeleteConfirmation(t *testing.T) {
	model := New(nil, policy.DefaultPolicy(), action.Options{DryRun: true, AllowDelete: true})
	model.items = dashboardFixture()
	model.cursor = len(model.items) - 1
	model.toggleCurrent()
	if len(model.selected) != 0 {
		t.Fatal("protected item was selected")
	}

	model.cursor = 0
	model.toggleCurrent()
	if len(model.selected) != 1 {
		t.Fatal("safe item was not selected")
	}
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'D'}})
	model = updated.(Model)
	if !model.confirmDelete {
		t.Fatal("delete did not enter confirmation state")
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	model = updated.(Model)
	if model.confirmDelete {
		t.Fatal("delete confirmation was not cancelled")
	}
}

func TestAgentNavigationFiltersVisibleSkills(t *testing.T) {
	model := New(nil, policy.DefaultPolicy(), action.Options{DryRun: true})
	model.items = dashboardFixture()

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRight})
	model = updated.(Model)
	if model.activeAgent != "claude" {
		t.Fatalf("active agent=%q want claude", model.activeAgent)
	}
	if got := len(model.visibleItems()); got != 3 {
		t.Fatalf("visible skills=%d want 3 for claude", got)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRight})
	model = updated.(Model)
	if model.activeAgent != "codex" {
		t.Fatalf("active agent=%q want codex", model.activeAgent)
	}
}

func TestBaseAgentTabsSupportArrowAndVimNavigation(t *testing.T) {
	model := New(nil, policy.DefaultPolicy(), action.Options{})
	updated, _ := model.Update(scanMsg{items: []policy.Assessment{
		{Skill: scan.Skill{ID: "claude-1", Harness: "claude", Name: "one"}},
		{Skill: scan.Skill{ID: "codex-1", Harness: "codex", Name: "one"}},
		{Skill: scan.Skill{ID: "codex-2", Harness: "codex", Name: "two"}},
	}})
	model = updated.(Model)

	if got, want := len(model.tabs), 3; got != want {
		t.Fatalf("tabs=%d want %d", got, want)
	}
	if got, want := len(model.currentItems()), 3; got != want {
		t.Fatalf("all tab items=%d want %d", got, want)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRight})
	model = updated.(Model)
	if got, want := model.currentTabName(), "claude"; got != want {
		t.Fatalf("right tab=%q want %q", got, want)
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	model = updated.(Model)
	if got, want := model.currentTabName(), "codex"; got != want {
		t.Fatalf("l tab=%q want %q", got, want)
	}
	if got, want := len(model.currentItems()), 2; got != want {
		t.Fatalf("codex tab items=%d want %d", got, want)
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyLeft})
	model = updated.(Model)
	if got, want := model.currentTabName(), "all"; got != want {
		t.Fatalf("left tab=%q want %q", got, want)
	}
}

func TestBaseSelectionSurvivesAgentTabChanges(t *testing.T) {
	model := New(nil, policy.DefaultPolicy(), action.Options{})
	updated, _ := model.Update(scanMsg{items: []policy.Assessment{
		{Skill: scan.Skill{ID: "claude-1", Harness: "claude", Name: "one"}, SafeToArchive: true},
		{Skill: scan.Skill{ID: "codex-1", Harness: "codex", Name: "one"}, SafeToArchive: true},
	}})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRight})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRight})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	model = updated.(Model)

	if got, want := len(model.selectedAssessments()), 2; got != want {
		t.Fatalf("selected assessments=%d want %d", got, want)
	}
}

func dashboardFixture() []policy.Assessment {
	return []policy.Assessment{
		{Skill: scan.Skill{ID: "browser", Harness: "claude", Name: "browser-automation", Path: "/tmp/claude/browser-automation", Bytes: 2936012, Files: 134}, Status: policy.StatusCandidate, Score: 105, SafeToArchive: true, Reasons: []string{"stale filesystem activity", "large on disk", "many files"}},
		{Skill: scan.Skill{ID: "research", Harness: "hermes", Name: "legacy-web-research", Path: "/tmp/hermes/legacy-web-research", Bytes: 843776, Files: 42}, Status: policy.StatusCandidate, Score: 80, SafeToArchive: true, Reasons: []string{"stale filesystem activity", "large on disk"}},
		{Skill: scan.Skill{ID: "python", Harness: "codex", Name: "old-python-helper", Path: "/tmp/codex/old-python-helper", Bytes: 42188, Files: 8}, Status: policy.StatusReview, Score: 45, SafeToArchive: true, Reasons: []string{"stale filesystem activity"}},
		{Skill: scan.Skill{ID: "context", Harness: "claude", Name: "giant-context-pack", Path: "/tmp/claude/giant-context-pack", Bytes: 1468006, Files: 36}, Status: policy.StatusReview, Score: 35, SafeToArchive: true, Reasons: []string{"large on disk"}},
		{Skill: scan.Skill{ID: "journal", Harness: "hermes", Name: "interstitial-journal", Path: "/tmp/hermes/interstitial-journal", Bytes: 19148, Files: 3}, Status: policy.StatusKeep, Score: 0, SafeToArchive: true, Reasons: []string{"recent and small"}},
		{Skill: scan.Skill{ID: "repo", Harness: "codex", Name: "repo-review", Path: "/tmp/codex/repo-review", Bytes: 9523, Files: 2}, Status: policy.StatusKeep, Score: 0, SafeToArchive: true, Reasons: []string{"recent and small"}},
		{Skill: scan.Skill{ID: "ux", Harness: "claude", Name: "ux-writing", Path: "/tmp/claude/ux-writing", Bytes: 12400, Files: 2}, Status: policy.StatusKeep, Score: 0, SafeToArchive: true, Reasons: []string{"recent and small"}},
		{Skill: scan.Skill{ID: "core", Harness: "shared", Name: "core-system", Path: "/tmp/shared/core-system", Bytes: 7987, Files: 4}, Status: policy.StatusProtected, Score: 0, SafeToArchive: false, Reasons: []string{"protected name/harness"}},
	}
}
