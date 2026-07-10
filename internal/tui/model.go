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
	items       []policy.Assessment
	cursor      int
	selected    map[string]struct{}
	message     string
	width       int
	height      int
	showDetails bool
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
		m.items = msg.items
		m.selected = map[string]struct{}{}
		if m.cursor >= len(m.items) {
			m.cursor = len(m.items) - 1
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
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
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
	help := "↑/k ↓/j move • space select • enter details • a archive • D delete • r rescan • q quit"
	if m.actionOpts.DryRun {
		help += " • dry-run"
	}

	var b strings.Builder
	b.WriteString(title + "\n")
	b.WriteString(status + "\n\n")

	if len(m.items) == 0 {
		b.WriteString("No skills discovered. Add roots with --root harness:path or config.json.\n")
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
		if end > len(m.items) {
			end = len(m.items)
		}
		for i := start; i < end; i++ {
			b.WriteString(m.renderRow(i))
			b.WriteByte('\n')
		}
	}

	if m.showDetails && len(m.items) > 0 {
		b.WriteString("\n")
		b.WriteString(m.renderDetails(m.items[m.cursor]))
	}
	if m.message != "" {
		b.WriteString("\n" + m.message + "\n")
	}
	b.WriteString("\n" + help + "\n")
	return b.String()
}

func (m Model) summary() string {
	counts := map[policy.Status]int{}
	for _, item := range m.items {
		counts[item.Status]++
	}
	return fmt.Sprintf("skills=%d candidate=%d review=%d keep=%d protected=%d selected=%d",
		len(m.items), counts[policy.StatusCandidate], counts[policy.StatusReview], counts[policy.StatusKeep], counts[policy.StatusProtected], len(m.selected))
}

func (m Model) renderRow(i int) string {
	item := m.items[i]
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
	if len(m.items) == 0 || m.cursor >= len(m.items) {
		return
	}
	item := m.items[m.cursor]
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
	for _, item := range m.items {
		if _, ok := m.selected[item.Skill.ID]; ok {
			out = append(out, item)
		}
	}
	return out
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
