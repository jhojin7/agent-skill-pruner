package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/local/agent-skill-pruner/internal/action"
	"github.com/local/agent-skill-pruner/internal/policy"
	"github.com/local/agent-skill-pruner/internal/scan"
)

type Model struct {
	roots       []scan.Root
	policy      policy.Policy
	actionOpts  action.Options
	tabs        []agentTab
	activeTab   int
	cursor      int
	selected    map[string]struct{}
	message     string
	width       int
	height      int
	showDetails bool
}

type agentTab struct {
	name  string
	items []policy.Assessment
}

func New(roots []scan.Root, p policy.Policy, actionOpts action.Options) Model {
	return Model{
		roots:      roots,
		policy:     p,
		actionOpts: actionOpts,
		selected:   map[string]struct{}{},
	}
}

func (m Model) Init() tea.Cmd {
	return m.rescanCmd()
}

type scanMsg struct {
	items []policy.Assessment
	err   error
}

type actionMsg struct {
	results []action.Result
	err     error
}

func (m Model) rescanCmd() tea.Cmd {
	return func() tea.Msg {
		skills, err := scan.Discover(scan.Options{Roots: m.roots})
		return scanMsg{items: policy.EvaluateAll(skills, m.policy), err: err}
	}
}

func (m Model) archiveSelectedCmd() tea.Cmd {
	selected := m.selectedAssessments()
	opts := m.actionOpts
	opts.Mode = action.ModeArchive
	return func() tea.Msg {
		results, err := action.ExecuteMany(selected, opts)
		return actionMsg{results: results, err: err}
	}
}

func (m Model) deleteSelectedCmd() tea.Cmd {
	selected := m.selectedAssessments()
	opts := m.actionOpts
	opts.Mode = action.ModeDelete
	return func() tea.Msg {
		results, err := action.ExecuteMany(selected, opts)
		return actionMsg{results: results, err: err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case scanMsg:
		if msg.err != nil {
			m.message = msg.err.Error()
		} else {
			m.message = fmt.Sprintf("scanned %d skills", len(msg.items))
		}
		m.setItems(msg.items)
		m.selected = map[string]struct{}{}
		if m.cursor >= len(m.currentItems()) {
			m.cursor = len(m.currentItems()) - 1
		}
		if m.cursor < 0 {
			m.cursor = 0
		}
	case actionMsg:
		if msg.err != nil {
			m.message = msg.err.Error()
		} else {
			m.message = fmt.Sprintf("applied %d operations", len(msg.results))
		}
		return m, m.rescanCmd()
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		case "r":
			m.message = "rescanning"
			return m, m.rescanCmd()
		case "j", "down":
			if m.cursor < len(m.currentItems())-1 {
				m.cursor++
			}
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "left", "h":
			m.moveTab(-1)
		case "right", "l":
			m.moveTab(1)
		case " ":
			m.toggleCurrent()
		case "a":
			if len(m.selected) == 0 {
				m.message = "nothing selected"
				break
			}
			m.message = "archiving selected"
			return m, m.archiveSelectedCmd()
		case "D":
			if len(m.selected) == 0 {
				m.message = "nothing selected"
				break
			}
			m.message = "deleting selected"
			return m, m.deleteSelectedCmd()
		case "enter":
			m.showDetails = !m.showDetails
		}
	}
	return m, nil
}

func (m Model) View() string {
	title := lipgloss.NewStyle().Bold(true).Render("agent-skill-pruner")
	status := m.summary()
	help := "←/h →/l agents • ↑/k ↓/j skills • space select • enter details • a archive • D delete • r rescan • q quit"
	if m.actionOpts.DryRun {
		help += " • dry-run"
	}

	var b strings.Builder
	b.WriteString(title + "\n")
	b.WriteString(m.renderTabs() + "\n")
	b.WriteString(status + "\n\n")

	items := m.currentItems()
	if len(items) == 0 {
		b.WriteString(fmt.Sprintf("No skills discovered for %s. Add roots with --root harness:path or config.json.\n", m.currentTabName()))
	} else {
		maxRows := 18
		if m.height > 8 {
			maxRows = m.height - 7
		}
		start := 0
		if m.cursor >= maxRows {
			start = m.cursor - maxRows + 1
		}
		end := start + maxRows
		if end > len(items) {
			end = len(items)
		}
		for i := start; i < end; i++ {
			b.WriteString(m.renderRow(i))
			b.WriteByte('\n')
		}
	}

	if m.showDetails && len(items) > 0 {
		b.WriteString("\n")
		b.WriteString(m.renderDetails(items[m.cursor]))
	}
	if m.message != "" {
		b.WriteString("\n" + m.message + "\n")
	}
	b.WriteString("\n" + help + "\n")
	return b.String()
}

func (m Model) summary() string {
	counts := map[policy.Status]int{}
	items := m.currentItems()
	for _, item := range items {
		counts[item.Status]++
	}
	return fmt.Sprintf("skills=%d candidate=%d review=%d keep=%d protected=%d selected=%d",
		len(items), counts[policy.StatusCandidate], counts[policy.StatusReview], counts[policy.StatusKeep], counts[policy.StatusProtected], len(m.selected))
}

func (m Model) renderRow(i int) string {
	item := m.currentItems()[i]
	cursor := " "
	if i == m.cursor {
		cursor = ">"
	}
	mark := " "
	if _, ok := m.selected[item.Skill.ID]; ok {
		mark = "x"
	}
	status := string(item.Status)
	return fmt.Sprintf("%s [%s] %-9s %3d  %-10s %-28s %8s  %s",
		cursor, mark, status, item.Score, item.Skill.Harness, truncate(item.Skill.Name, 28), humanBytes(item.Skill.Bytes), strings.Join(item.Reasons, ", "))
}

func (m Model) renderDetails(item policy.Assessment) string {
	return fmt.Sprintf("%s\npath: %s\nmanifest: %s\nfiles: %d\nbytes: %d\nmodified: %s\nreasons: %s\n",
		item.Skill.Name,
		item.Skill.Path,
		item.Skill.ManifestPath,
		item.Skill.Files,
		item.Skill.Bytes,
		item.Skill.LastModified.Format("2006-01-02 15:04:05"),
		strings.Join(item.Reasons, "; "),
	)
}

func (m *Model) toggleCurrent() {
	items := m.currentItems()
	if len(items) == 0 || m.cursor >= len(items) {
		return
	}
	item := items[m.cursor]
	if !item.SafeToArchive {
		m.message = "protected item cannot be selected"
		return
	}
	if _, ok := m.selected[item.Skill.ID]; ok {
		delete(m.selected, item.Skill.ID)
		return
	}
	m.selected[item.Skill.ID] = struct{}{}
}

func (m Model) selectedAssessments() []policy.Assessment {
	out := []policy.Assessment{}
	for _, tab := range m.tabs {
		if tab.name == "all" {
			continue
		}
		for _, item := range tab.items {
			if _, ok := m.selected[item.Skill.ID]; ok {
				out = append(out, item)
			}
		}
	}
	return out
}

func (m Model) currentItems() []policy.Assessment {
	if m.activeTab < 0 || m.activeTab >= len(m.tabs) {
		return nil
	}
	return m.tabs[m.activeTab].items
}

func (m Model) currentTabName() string {
	if m.activeTab < 0 || m.activeTab >= len(m.tabs) {
		return "all agents"
	}
	return m.tabs[m.activeTab].name
}

func (m Model) renderTabs() string {
	if len(m.tabs) == 0 {
		return "agents: none"
	}
	active := lipgloss.NewStyle().Bold(true).Underline(true)
	parts := make([]string, 0, len(m.tabs))
	for i, tab := range m.tabs {
		label := fmt.Sprintf("%s(%d)", tab.name, len(tab.items))
		if i == m.activeTab {
			label = active.Render("[" + label + "]")
		}
		parts = append(parts, label)
	}
	return "agents: " + strings.Join(parts, "  ")
}

func (m *Model) setItems(items []policy.Assessment) {
	previousName := m.currentTabName()
	tabs := []agentTab{{name: "all", items: items}}
	indexes := map[string]int{}
	for _, item := range items {
		name := item.Skill.Harness
		index, ok := indexes[name]
		if !ok {
			index = len(tabs)
			indexes[name] = index
			tabs = append(tabs, agentTab{name: name})
		}
		tabs[index].items = append(tabs[index].items, item)
	}
	m.tabs = tabs
	m.activeTab = 0
	for i, tab := range tabs {
		if tab.name == previousName {
			m.activeTab = i
			break
		}
	}
}

func (m *Model) moveTab(delta int) {
	if len(m.tabs) < 2 {
		return
	}
	m.activeTab = (m.activeTab + delta + len(m.tabs)) % len(m.tabs)
	m.cursor = 0
	m.showDetails = false
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%dB", n)
	}
	div, exp := int64(unit), 0
	for q := n / unit; q >= unit; q /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f%c", float64(n)/float64(div), "KMGTPE"[exp])
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return s[:n]
	}
	return s[:n-1] + "…"
}
