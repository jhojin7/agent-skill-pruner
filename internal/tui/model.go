package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	charmansi "github.com/charmbracelet/x/ansi"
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
	items       []policy.Assessment
	cursor      int
	selected    map[string]struct{}
	message     string
	width       int
	height      int
	showDetails bool

	scanState     string
	activeAgent   string
	confirmDelete bool
}

type agentTab struct {
	name  string
	items []policy.Assessment
}

func New(roots []scan.Root, p policy.Policy, actionOpts action.Options) Model {
	return Model{
		roots:       roots,
		policy:      p,
		actionOpts:  actionOpts,
		selected:    map[string]struct{}{},
		showDetails: true,
		scanState:   "starting",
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
		m.items = msg.items
		m.selected = map[string]struct{}{}
		if msg.err != nil {
			m.scanState = "error"
			m.message = msg.err.Error()
		} else {
			m.scanState = "ready"
			m.message = fmt.Sprintf("scanned %d skills", len(msg.items))
		}
		m.setItems(msg.items)
		m.ensureAgent()
		m.clampCursor()
	case actionMsg:
		m.confirmDelete = false
		if msg.err != nil {
			m.message = msg.err.Error()
		} else {
			m.message = fmt.Sprintf("applied %d operations", len(msg.results))
			if m.actionOpts.DryRun {
				m.message += " (dry-run; no files changed)"
			}
		}
		m.scanState = "scanning"
		return m, m.rescanCmd()
	case tea.KeyMsg:
		if m.confirmDelete {
			switch msg.String() {
			case "y":
				m.confirmDelete = false
				m.message = "deleting selected"
				return m, m.deleteSelectedCmd()
			case "n", "esc":
				m.confirmDelete = false
				m.message = "delete cancelled"
			}
			return m, nil
		}

		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		case "r":
			m.scanState = "scanning"
			m.message = "rescanning"
			return m, m.rescanCmd()
		case "j", "down":
			m.moveCursor(1)
		case "k", "up":
			m.moveCursor(-1)
		case "home", "g":
			m.cursor = 0
		case "end", "G":
			m.cursor = maxInt(0, len(m.visibleItems())-1)
		case "left", "h":
			m.moveAgent(-1)
		case "right", "l", "tab":
			m.moveAgent(1)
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
			m.beginDelete()
		case "enter":
			m.showDetails = !m.showDetails
		}
	}
	return m, nil
}

func (m Model) View() string {
	width, height := m.width, m.height
	if width <= 0 {
		width = defaultViewWidth
	}
	if height <= 0 {
		height = defaultViewHeight
	}

	header := m.renderHeader(width)
	metrics := m.renderMetrics(width)
	navigation := m.renderAgentNav(width)
	footer := m.renderFooter(width)
	message := m.renderMessage(width)
	reserved := lipgloss.Height(header) + lipgloss.Height(metrics) + lipgloss.Height(navigation) + lipgloss.Height(footer)
	if message != "" {
		reserved += lipgloss.Height(message)
	}
	contentHeight := height - reserved - 1
	if contentHeight < 8 {
		contentHeight = 8
	}

	parts := []string{header, metrics, navigation, m.renderContent(width, contentHeight)}
	if message != "" {
		parts = append(parts, message)
	}
	parts = append(parts, footer)
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func (m Model) renderHeader(width int) string {
	state := strings.ToUpper(m.scanState)
	if state == "" {
		state = "STARTING"
	}
	return fitLine(
		titleStyle.Render("agent-skill-pruner")+
			"  "+mutedStyle.Render("SCAN")+" "+badgeStyle(m.scanState == "ready").Render(state)+
			"  "+badgeStyle(m.actionOpts.DryRun).Render(dryRunLabel(m.actionOpts.DryRun)),
		width,
	)
}

func (m Model) renderMetrics(width int) string {
	counts := m.counts()
	metrics := []struct {
		label  string
		count  int
		status policy.Status
		color  lipgloss.Color
	}{
		{"CANDIDATE", counts[policy.StatusCandidate], policy.StatusCandidate, colorOrange},
		{"REVIEW", counts[policy.StatusReview], policy.StatusReview, colorYellow},
		{"KEEP", counts[policy.StatusKeep], policy.StatusKeep, colorGreen},
		{"PROTECTED", counts[policy.StatusProtected], policy.StatusProtected, colorGray},
		{"SELECTED", len(m.selected), "", colorCyan},
	}

	if width >= 96 {
		cards := make([]string, 0, len(metrics))
		for _, metric := range metrics {
			style := metricStyle(metric.status)
			if metric.label == "SELECTED" {
				style = lipgloss.NewStyle().Foreground(metric.color).Bold(true)
			}
			card := lipgloss.NewStyle().
				Width(16).
				Padding(0, 1).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(metric.color).
				Render(style.Render(fmt.Sprintf("%3d %-9s", metric.count, metric.label)))
			cards = append(cards, card)
		}
		return fitLine(lipgloss.JoinHorizontal(lipgloss.Top, cards...), width)
	}

	parts := make([]string, 0, len(metrics))
	for _, metric := range metrics {
		style := metricStyle(metric.status)
		if metric.label == "SELECTED" {
			style = lipgloss.NewStyle().Foreground(metric.color).Bold(true)
		}
		parts = append(parts, style.Render(fmt.Sprintf("%d %s", metric.count, metric.label)))
	}
	return fitLine(strings.Join(parts, "  "), width)
}

func (m Model) renderAgentNav(width int) string {
	tabs := m.agentTabs()
	parts := []string{labelStyle.Render("AGENTS")}
	for _, tab := range tabs {
		active := tab.name == m.activeAgent || (tab.name == "all" && m.activeAgent == "")
		label := fmt.Sprintf("%s %d", strings.ToUpper(tab.name), len(tab.items))
		style := lipgloss.NewStyle().Padding(0, 1)
		if active {
			style = style.Background(colorAccent).Foreground(lipgloss.Color("#1E1B4B")).Bold(true)
		} else {
			style = style.Foreground(colorGray)
		}
		parts = append(parts, style.Render("["+label+"]"))
	}
	return fitLine(strings.Join(parts, " "), width)
}

func (m Model) renderContent(width, height int) string {
	if len(m.items) == 0 {
		return renderPanel("SKILLS", []string{
			mutedStyle.Render("No skills discovered."),
			mutedStyle.Render("Add roots with --root harness:path or config.json."),
		}, width, height, true)
	}

	if width >= wideLayoutBreakpoint && m.showDetails {
		listWidth := int(float64(width) * 0.57)
		if listWidth < 52 {
			listWidth = 52
		}
		if listWidth > width-40 {
			listWidth = width - 40
		}
		detailWidth := width - listWidth - 1
		return lipgloss.JoinHorizontal(
			lipgloss.Top,
			m.renderListPanel(listWidth, height),
			" ",
			m.renderDetailPanel(detailWidth, height),
		)
	}

	if m.showDetails {
		detailHeight := 9
		listHeight := height - detailHeight - 1
		if listHeight < 5 {
			return m.renderListPanel(width, height)
		}
		return lipgloss.JoinVertical(
			lipgloss.Left,
			m.renderListPanel(width, listHeight),
			m.renderDetailPanel(width, detailHeight),
		)
	}
	return m.renderListPanel(width, height)
}

func (m Model) renderListPanel(width, height int) string {
	items := m.visibleItems()
	innerWidth := maxInt(20, width-4)
	columns := tableColumns(innerWidth)
	lines := []string{
		mutedStyle.Render(fmt.Sprintf("%s · %d visible", m.activeAgentLabel(), len(items))),
		mutedStyle.Render(formatTableRow("", "", "STATUS", "SCORE", "HARNESS", "SKILL", "SIZE", columns)),
	}

	innerHeight := maxInt(1, height-2)
	rowLimit := maxInt(1, innerHeight-len(lines))
	start := 0
	if m.cursor >= rowLimit {
		start = m.cursor - rowLimit + 1
	}
	if start+rowLimit > len(items) {
		start = maxInt(0, len(items)-rowLimit)
	}
	end := minInt(len(items), start+rowLimit)
	for i := start; i < end; i++ {
		_, selected := m.selected[items[i].Skill.ID]
		lines = append(lines, m.renderRow(items[i], i == m.cursor, selected, columns))
	}
	if len(items) > rowLimit {
		lines = append(lines, mutedStyle.Render(fmt.Sprintf("  %d-%d of %d · j/k scroll", start+1, end, len(items))))
	}
	return renderPanel("SKILL LIST", lines, width, height, true)
}

func (m Model) renderRow(item policy.Assessment, current, selected bool, columns tableColumnWidths) string {
	cursor := " "
	if current {
		cursor = "›"
	}
	mark := "[ ]"
	if selected {
		mark = "[x]"
	}
	if !item.SafeToArchive {
		mark = "[!]"
	}

	row := formatTableRow(cursor, mark,
		statusStyle(item.Status).Render(padRight(strings.ToUpper(string(item.Status)), columns.status)),
		fmt.Sprintf("%*d", columns.score, item.Score),
		padRight(truncate(item.Skill.Harness, columns.harness), columns.harness),
		padRight(truncate(item.Skill.Name, columns.name), columns.name),
		fmt.Sprintf("%*s", columns.size, humanBytes(item.Skill.Bytes)),
		columns,
	)
	return selectedRowStyle(selected).Render(row)
}

func (m Model) renderDetailPanel(width, height int) string {
	item, ok := m.currentAssessment()
	if !ok {
		return renderPanel("DETAIL", []string{mutedStyle.Render("Select a skill to inspect it.")}, width, height, false)
	}

	title := fmt.Sprintf("DETAIL · %s · %s", item.Skill.Name, item.Skill.Harness)
	lines := []string{
		statusStyle(item.Status).Render(strings.ToUpper(string(item.Status))) + "  " +
			mutedStyle.Render(fmt.Sprintf("score %d", item.Score)),
		detailLine("path", item.Skill.Path),
		detailLine("manifest", item.Skill.ManifestPath),
		detailLine("files", fmt.Sprintf("%d · bytes %s", item.Skill.Files, humanBytes(item.Skill.Bytes))),
		detailLine("modified", formatModified(item)),
		detailLine("reasons", strings.Join(item.Reasons, "; ")),
	}
	if !item.SafeToArchive {
		lines = append(lines, warningStyle.Render("PROTECTED · selection locked"))
	}
	return renderPanel(title, lines, width, height, false)
}

func (m Model) renderMessage(width int) string {
	if m.confirmDelete {
		return fitLine(warningStyle.Render("DELETE CONFIRMATION")+" "+helpStyle.Render("press y to continue · n to cancel · no files move until confirmed"), width)
	}
	if m.message == "" {
		return ""
	}
	return fitLine(messageStyle.Render("● "+m.message), width)
}

func (m Model) renderFooter(width int) string {
	navigation := keyGroup("NAV", "↑↓/jk move", "←→/hl agent", "enter details")
	actions := keyGroup("ACTIONS", "space select", "a archive", "D delete")
	system := keyGroup("SYSTEM", "r rescan", "q quit")
	warning := "DRY-RUN · archive default · D requires allow-delete + confirmation"
	if !m.actionOpts.DryRun {
		warning = "LIVE · archive default · D requires allow-delete + confirmation"
	}

	if width < 92 {
		return strings.Join([]string{
			fitLine(navigation, width),
			fitLine(actions+"  "+system, width),
			fitLine(warningStyle.Render(warning), width),
		}, "\n")
	}
	return strings.Join([]string{
		fitLine(navigation+"  "+actions+"  "+system, width),
		fitLine(warningStyle.Render(warning), width),
	}, "\n")
}

func (m Model) counts() map[policy.Status]int {
	counts := map[policy.Status]int{}
	for _, item := range m.items {
		counts[item.Status]++
	}
	return counts
}

func (m Model) visibleItems() []policy.Assessment {
	return m.currentItems()
}

func (m Model) currentItems() []policy.Assessment {
	if len(m.tabs) > 0 && m.activeTab >= 0 && m.activeTab < len(m.tabs) {
		return m.tabs[m.activeTab].items
	}
	if m.activeAgent == "" {
		return m.items
	}
	items := make([]policy.Assessment, 0)
	for _, item := range m.items {
		if strings.EqualFold(item.Skill.Harness, m.activeAgent) {
			items = append(items, item)
		}
	}
	return items
}

func (m Model) currentAssessment() (policy.Assessment, bool) {
	items := m.visibleItems()
	if len(items) == 0 || m.cursor < 0 || m.cursor >= len(items) {
		return policy.Assessment{}, false
	}
	return items[m.cursor], true
}

func (m Model) agentTabs() []agentTab {
	if len(m.tabs) > 0 {
		return m.tabs
	}
	itemsByAgent := map[string][]policy.Assessment{}
	for _, item := range m.items {
		itemsByAgent[item.Skill.Harness] = append(itemsByAgent[item.Skill.Harness], item)
	}
	names := make([]string, 0, len(itemsByAgent))
	for name := range itemsByAgent {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})
	tabs := []agentTab{{name: "all", items: m.items}}
	for _, name := range names {
		tabs = append(tabs, agentTab{name: name, items: itemsByAgent[name]})
	}
	return tabs
}

func (m Model) activeAgentLabel() string {
	if m.activeAgent == "" {
		return "ALL AGENTS"
	}
	return strings.ToUpper(m.activeAgent)
}

func (m *Model) ensureAgent() {
	if len(m.tabs) > 0 && m.activeTab >= 0 && m.activeTab < len(m.tabs) {
		if m.tabs[m.activeTab].name == "all" {
			m.activeAgent = ""
		} else {
			m.activeAgent = m.tabs[m.activeTab].name
		}
		return
	}
	if m.activeAgent == "" {
		return
	}
	for _, tab := range m.agentTabs() {
		if tab.name == m.activeAgent {
			return
		}
	}
	m.activeAgent = ""
}

func (m *Model) moveAgent(delta int) {
	tabs := m.agentTabs()
	if len(tabs) == 0 {
		return
	}
	current := 0
	for i, tab := range tabs {
		if tab.name == m.activeAgent || (tab.name == "all" && m.activeAgent == "") {
			current = i
			break
		}
	}
	next := (current + delta) % len(tabs)
	if next < 0 {
		next += len(tabs)
	}
	if tabs[next].name == "all" {
		m.activeAgent = ""
	} else {
		m.activeAgent = tabs[next].name
	}
	if len(m.tabs) > 0 {
		for i, tab := range m.tabs {
			if tab.name == tabs[next].name {
				m.activeTab = i
				break
			}
		}
	}
	m.cursor = 0
}

func (m Model) currentTabName() string {
	if len(m.tabs) > 0 && m.activeTab >= 0 && m.activeTab < len(m.tabs) {
		return m.tabs[m.activeTab].name
	}
	if m.activeAgent == "" {
		return "all"
	}
	return m.activeAgent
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
	m.items = items
	m.tabs = tabs
	m.activeTab = 0
	for i, tab := range tabs {
		if tab.name == previousName {
			m.activeTab = i
			break
		}
	}
	m.ensureAgent()
}

func (m *Model) moveCursor(delta int) {
	length := len(m.visibleItems())
	if length == 0 {
		m.cursor = 0
		return
	}
	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= length {
		m.cursor = length - 1
	}
}

func (m *Model) clampCursor() {
	length := len(m.visibleItems())
	if length == 0 {
		m.cursor = 0
		return
	}
	if m.cursor >= length {
		m.cursor = length - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *Model) beginDelete() {
	if len(m.selected) == 0 {
		m.message = "nothing selected"
		return
	}
	if !m.actionOpts.AllowDelete {
		m.message = "delete disabled: rerun with --allow-delete (and --apply for live deletion)"
		return
	}
	m.confirmDelete = true
	m.message = ""
}

func (m *Model) toggleCurrent() {
	item, ok := m.currentAssessment()
	if !ok {
		return
	}
	if !item.SafeToArchive {
		m.message = "protected item cannot be selected"
		return
	}
	if _, ok := m.selected[item.Skill.ID]; ok {
		delete(m.selected, item.Skill.ID)
		m.message = fmt.Sprintf("unselected %s", item.Skill.Name)
		return
	}
	m.selected[item.Skill.ID] = struct{}{}
	m.message = fmt.Sprintf("selected %s", item.Skill.Name)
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
	if n <= 0 {
		return ""
	}
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return s[:n]
	}
	return s[:n-1] + "…"
}

type tableColumnWidths struct {
	status  int
	score   int
	harness int
	name    int
	size    int
}

func tableColumns(width int) tableColumnWidths {
	columns := tableColumnWidths{status: 9, score: 5, harness: 11, size: 8}
	columns.name = width - 14 - columns.status - columns.score - columns.harness - columns.size
	if columns.name < 8 {
		columns.harness = 8
		columns.name = width - 14 - columns.status - columns.score - columns.harness - columns.size
	}
	if columns.name < 6 {
		columns.status = 7
		columns.name = width - 14 - columns.status - columns.score - columns.harness - columns.size
	}
	if columns.name < 1 {
		columns.name = 1
	}
	return columns
}

func formatTableRow(cursor, mark, status, score, harness, name, size string, columns tableColumnWidths) string {
	return fmt.Sprintf("%s %-3s %-*s %*s %-*s %-*s %*s",
		cursor, mark, columns.status, status, columns.score, score,
		columns.harness, harness, columns.name, name, columns.size, size)
}

func detailLine(label, value string) string {
	return labelStyle.Render(fmt.Sprintf("%-9s", label)) + " " + valueStyle.Render(value)
}

func formatModified(item policy.Assessment) string {
	if item.Skill.LastModified.IsZero() {
		return "-"
	}
	return item.Skill.LastModified.Format("2006-01-02 15:04:05")
}

func renderPanel(title string, lines []string, width, height int, focused bool) string {
	innerWidth := maxInt(1, width-4)
	innerHeight := maxInt(1, height-2)
	content := make([]string, 0, innerHeight)
	content = append(content, titleStyle.Render(truncate(title, innerWidth)))
	for _, line := range lines {
		content = append(content, fitLine(line, innerWidth))
	}
	if len(content) > innerHeight {
		content = content[:innerHeight]
	}
	for len(content) < innerHeight {
		content = append(content, "")
	}
	return panelStyle(focused).Width(innerWidth).Height(innerHeight).Render(strings.Join(content, "\n"))
}

func keyGroup(name string, entries ...string) string {
	return labelStyle.Render(name) + " " + strings.Join(entries, "  ")
}

func dryRunLabel(dryRun bool) string {
	if dryRun {
		return "DRY-RUN"
	}
	return "LIVE"
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

func fitLine(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	return charmansi.Truncate(s, width, "…")
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
