package themes

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type logTheme struct{}

// Log renders a scrollable viewport of raw brew output, styled.
func Log() Theme { return logTheme{} }

func (logTheme) Name() string  { return "log" }
func (logTheme) Init() tea.Cmd { return nil }

func (logTheme) View(m Model) string {
	done, failed, _ := countByPhase(m.PackageStates())
	total := len(m.Packages())

	hdr := header(total, done, failed)

	lines := m.CurrentLog()
	h := m.Height() - 4
	if h < 1 {
		h = 20
	}
	if len(lines) > h {
		lines = lines[len(lines)-h:]
	}

	// Style each line: errors red, ==> lines amber, rest muted. Truncate to width.
	paneW := m.Width() - 2
	styled := make([]string, len(lines))
	for i, l := range lines {
		if len(l) > paneW {
			l = l[:paneW-1] + "…"
		}
		switch {
		case strings.HasPrefix(l, "Error:") || strings.HasPrefix(l, "Warning:"):
			styled[i] = styleFailed.Render(l)
		case strings.HasPrefix(l, "==>"):
			styled[i] = styleBeer.Render(l)
		default:
			styled[i] = styleMuted.Render(l)
		}
	}

	return strings.Join(append([]string{hdr, ""}, styled...), "\n")
}
