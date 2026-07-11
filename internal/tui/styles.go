package tui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/local/agent-skill-pruner/internal/policy"
)

const (
	wideLayoutBreakpoint = 110
	defaultViewWidth     = 100
	defaultViewHeight    = 30

	colorAccent   = lipgloss.Color("#A78BFA")
	colorCyan     = lipgloss.Color("#22D3EE")
	colorOrange   = lipgloss.Color("#FB923C")
	colorYellow   = lipgloss.Color("#FACC15")
	colorGreen    = lipgloss.Color("#4ADE80")
	colorGray     = lipgloss.Color("#94A3B8")
	colorRed      = lipgloss.Color("#F87171")
	colorMuted    = lipgloss.Color("#64748B")
	colorBorder   = lipgloss.Color("#334155")
	colorPanel    = lipgloss.Color("#1E293B")
	colorSelected = lipgloss.Color("#164E63")
)

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	mutedStyle   = lipgloss.NewStyle().Foreground(colorMuted)
	labelStyle   = lipgloss.NewStyle().Foreground(colorGray).Bold(true)
	valueStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#E2E8F0"))
	keyStyle     = lipgloss.NewStyle().Foreground(colorCyan).Bold(true)
	helpStyle    = lipgloss.NewStyle().Foreground(colorGray)
	warningStyle = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	messageStyle = lipgloss.NewStyle().Foreground(colorYellow)
)

func statusStyle(status policy.Status) lipgloss.Style {
	style := lipgloss.NewStyle().Bold(true)
	switch status {
	case policy.StatusCandidate:
		return style.Foreground(colorOrange)
	case policy.StatusReview:
		return style.Foreground(colorYellow)
	case policy.StatusKeep:
		return style.Foreground(colorGreen)
	case policy.StatusProtected:
		return style.Foreground(colorGray)
	default:
		return style.Foreground(colorGray)
	}
}

func panelStyle(focused bool) lipgloss.Style {
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		BorderForeground(colorBorder)
	if focused {
		return style.BorderForeground(colorAccent)
	}
	return style
}

func selectedRowStyle(selected bool) lipgloss.Style {
	if selected {
		return lipgloss.NewStyle().Background(colorSelected)
	}
	return lipgloss.NewStyle()
}

func badgeStyle(active bool) lipgloss.Style {
	style := lipgloss.NewStyle().Padding(0, 1).Bold(true)
	if active {
		return style.Foreground(lipgloss.Color("#052E16")).Background(colorGreen)
	}
	return style.Foreground(colorGray).Background(colorPanel)
}

func metricStyle(status policy.Status) lipgloss.Style {
	return statusStyle(status).Bold(true)
}
