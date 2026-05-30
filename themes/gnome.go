package themes

import (
	"fmt"
	"math"
	"strings"

	"github.com/castrojo/brewlove/brew"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// gnomeTheme renders a compact progress popup that mimics GNOME Software's
// installation dialog. Sized for GnomeDialogCols×GnomeDialogRows.
// On Ptyxis it emits an xterm resize escape sequence at Init time since
// Ptyxis has no CLI geometry flags. On Ghostty the launcher handles sizing.
type GnomeTheme struct {
	pulse int // animation frame for indeterminate progress bar
}

func Gnome() Theme { return &GnomeTheme{} }

func (g *GnomeTheme) Name() string { return "gnome" }

func (g *GnomeTheme) Init() tea.Cmd {
	return tea.Batch(
		// Request terminal resize — works on both Ptyxis (VTE) and Ghostty.
		// Ghostty also honours this even if the window was pre-sized by the launcher.
		resizeTermCmd(GnomeDialogRows, GnomeDialogCols),
		GnomeTickCmd(),
	)
}

// resizeTermCmd emits the xterm window resize escape sequence.
// \033[8;<rows>;<cols>t — "resize the terminal to <rows>×<cols> characters".
func resizeTermCmd(rows, cols int) tea.Cmd {
	return func() tea.Msg {
		fmt.Printf("\033[8;%d;%dt", rows, cols)
		return nil
	}
}

func (g *GnomeTheme) Tick() { g.pulse++ }

func (g *GnomeTheme) View(m Model) string {
	w := GnomeDialogCols
	done, failed, _ := countByPhase(m.PackageStates())
	total := len(m.Packages())

	accent := lipgloss.NewStyle().Foreground(m.AccentColor().Hex)
	accentBold := lipgloss.NewStyle().Foreground(m.AccentColor().Hex).Bold(true)

	// Title row
	title := accentBold.Render("🍺  brewlove")

	// Active package: find the one currently downloading or installing
	activePkg := ""
	for _, s := range m.PackageStates() {
		switch s.Phase {
		case brew.PhaseDownload, brew.PhaseInstall, brew.PhaseCleanup:
			activePkg = s.Pkg.Name
		}
	}
	if activePkg == "" && total > 0 && done < total {
		activePkg = m.Packages()[0].Name
	}

	// Package + version line
	pkgLine := ""
	if activePkg != "" {
		for _, p := range m.Packages() {
			if p.Name == activePkg {
				pkgLine = fmt.Sprintf("%-26s  %s → %s",
					p.Name,
					styleMuted.Render(p.InstalledVsn),
					accent.Render(p.CurrentVersion),
				)
				break
			}
		}
	}

	// Progress bar
	barWidth := w - 12
	bar := progressBar(done, total, barWidth, g.pulse, m.AccentColor().Hex)

	// Count line
	var countLine string
	switch {
	case total == 0:
		countLine = styleMuted.Render("Nothing to upgrade")
	case done+failed >= total:
		if failed > 0 {
			countLine = styleFailed.Render(fmt.Sprintf("%d upgraded, %d failed", done, failed))
		} else {
			countLine = styleSucceeded.Render(fmt.Sprintf("All %d packages upgraded", done))
		}
	default:
		countLine = styleMuted.Render(fmt.Sprintf("%d of %d", done, total))
	}

	// Compose inner content (fits in GnomeDialogCols-4 chars)
	inner := strings.Join([]string{
		"",
		"  " + title,
		"",
		"  " + pkgLine,
		"",
		"  " + bar + "  " + countLine,
		"",
	}, "\n")

	// Outer rounded border using the accent color
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.AccentColor().Hex).
		Width(w - 2).
		Render(inner)

	return box
}

// progressBar renders a filled/empty bar. Uses pulse for indeterminate animation
// when no packages have completed yet.
func progressBar(done, total, width int, pulse int, accent lipgloss.Color) string {
	if total == 0 {
		return strings.Repeat("─", width)
	}

	filled := int(math.Round(float64(done) / float64(total) * float64(width)))

	// Indeterminate pulse when nothing is done yet
	if done == 0 {
		pulse = pulse % (width * 2)
		pos := pulse
		if pos >= width {
			pos = width*2 - pos
		}
		seg := make([]rune, width)
		for i := range seg {
			seg[i] = '░'
		}
		start := pos - 4
		if start < 0 {
			start = 0
		}
		end := pos + 4
		if end > width {
			end = width
		}
		for i := start; i < end; i++ {
			seg[i] = '█'
		}
		return lipgloss.NewStyle().Foreground(accent).Render(string(seg))
	}

	filledStr := lipgloss.NewStyle().Foreground(accent).Render(strings.Repeat("█", filled))
	emptyStr := styleMuted.Render(strings.Repeat("░", width-filled))
	return filledStr + emptyStr
}

var _ Theme = &GnomeTheme{}
