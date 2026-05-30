package themes

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	styleRetroBox = lipgloss.NewStyle().
			Border(lipgloss.ASCIIBorder()).
			BorderForeground(colorBeer).
			Padding(0, 1)

	styleRetroTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorBeer)

	styleRetroMuted = lipgloss.NewStyle().
			Foreground(colorMuted)
)

type retro struct{}

func Retro() Theme { return retro{} }

func (retro) Name() string  { return "retro" }
func (retro) Init() tea.Cmd { return nil }

func (retro) View(m Model) string {
	w := m.Width()
	if w < 40 {
		w = 80
	}
	done, failed, _ := countByPhase(m.PackageStates())
	total := len(m.Packages())

	title := styleRetroTitle.Render("*** BREWLOVE v0.1 ***")
	stats := styleRetroMuted.Render(
		strings.Repeat("-", 40) + "\n" +
			strings.Repeat(" ", 2) +
			"Total: " + pad(total) +
			"  Done: " + pad(done) +
			"  Errors: " + pad(failed) + "\n" +
			strings.Repeat("-", 40),
	)

	rows := packageRows(m, m.Height()-10)
	inner := strings.Join([]string{title, stats, rows}, "\n")

	return styleRetroBox.Width(w - 4).Render(inner)
}

func pad(n int) string {
	return fmt.Sprintf("%d", n)
}
