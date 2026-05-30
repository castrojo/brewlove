package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Expose shared styles to model.go without a separate package.
var (
	styleTitle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFACD")).Padding(0, 1)
	styleBeer      = lipgloss.NewStyle().Foreground(lipgloss.Color("#F5A623"))
	styleSucceeded = lipgloss.NewStyle().Foreground(lipgloss.Color("#27C93F"))
	styleFailed    = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5F56"))
	styleMuted     = lipgloss.NewStyle().Foreground(lipgloss.Color("#626262"))
)

func main() {
	cfg := parseFlags()

	m := initialModel(cfg.pkg, cfg.theme, cfg.dryRun, cfg.noConfirm)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "brewlove:", err)
		os.Exit(1)
	}
}
