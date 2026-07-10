package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/agent-skill-pruner/internal/action"
	"github.com/local/agent-skill-pruner/internal/policy"
	"github.com/local/agent-skill-pruner/internal/scan"
)

func TestAgentTabsSupportArrowAndVimNavigation(t *testing.T) {
	m := New(nil, policy.DefaultPolicy(), action.Options{})
	updated, _ := m.Update(scanMsg{items: []policy.Assessment{
		{Skill: scan.Skill{ID: "claude-1", Harness: "claude", Name: "one"}},
		{Skill: scan.Skill{ID: "codex-1", Harness: "codex", Name: "one"}},
		{Skill: scan.Skill{ID: "codex-2", Harness: "codex", Name: "two"}},
	}})
	m = updated.(Model)

	if got, want := len(m.tabs), 3; got != want {
		t.Fatalf("tabs=%d want %d", got, want)
	}
	if got, want := len(m.currentItems()), 3; got != want {
		t.Fatalf("all tab items=%d want %d", got, want)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = updated.(Model)
	if got, want := m.currentTabName(), "claude"; got != want {
		t.Fatalf("right tab=%q want %q", got, want)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	m = updated.(Model)
	if got, want := m.currentTabName(), "codex"; got != want {
		t.Fatalf("l tab=%q want %q", got, want)
	}
	if got, want := len(m.currentItems()), 2; got != want {
		t.Fatalf("codex tab items=%d want %d", got, want)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = updated.(Model)
	if got, want := m.currentTabName(), "claude"; got != want {
		t.Fatalf("h tab=%q want %q", got, want)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m = updated.(Model)
	if got, want := m.currentTabName(), "all"; got != want {
		t.Fatalf("left tab=%q want %q", got, want)
	}
}

func TestSelectionSurvivesAgentTabChanges(t *testing.T) {
	m := New(nil, policy.DefaultPolicy(), action.Options{})
	updated, _ := m.Update(scanMsg{items: []policy.Assessment{
		{Skill: scan.Skill{ID: "claude-1", Harness: "claude", Name: "one"}, SafeToArchive: true},
		{Skill: scan.Skill{ID: "codex-1", Harness: "codex", Name: "one"}, SafeToArchive: true},
	}})
	m = updated.(Model)

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	m = updated.(Model)

	if got, want := len(m.selectedAssessments()), 2; got != want {
		t.Fatalf("selected assessments=%d want %d", got, want)
	}
}
