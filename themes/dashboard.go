package themes

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type dashboard struct{}

// Dashboard returns the default full-screen theme with package list + log pane.
func Dashboard() Theme { return dashboard{} }

func (dashboard) Name() string    { return "dashboard" }
func (dashboard) Init() tea.Cmd   { return nil }

func (dashboard) View(m Model) string {
	w := m.Width()
	if w < 40 {
		w = 80
	}
	done, failed, _ := countByPhase(m.PackageStates())
	total := len(m.Packages())

	hdr := header(total, done, failed)

	listH := (m.Height() - 6) * 2 / 3
	if listH < 4 {
		listH = 4
	}
	logH := m.Height() - listH - 6
	if logH < 3 {
		logH = 3
	}

	listPane := styleBorder.
		Width(w - 4).
		Height(listH).
		Render(packageRows(m, listH-2))

	// Log pane: last N lines, truncated to pane width to avoid wrapping
	logLines := m.CurrentLog()
	paneW := w - 6 // inner width inside border + padding
	truncated := make([]string, len(logLines))
	for i, l := range logLines {
		if len(l) > paneW {
			truncated[i] = l[:paneW-1] + "…"
		} else {
			truncated[i] = l
		}
	}
	if len(truncated) > logH {
		truncated = truncated[len(truncated)-logH:]
	}
	logContent := strings.Join(truncated, "\n")
	logPane := styleBorder.
		Width(w - 4).
		Height(logH).
		Render(styleMuted.Render(logContent))

	return lipgloss.JoinVertical(lipgloss.Left, hdr, "", listPane, "", logPane)
}
