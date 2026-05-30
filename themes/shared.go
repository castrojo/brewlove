package themes

import (
	"fmt"
	"strings"

	"github.com/castrojo/brewlove/brew"
	"github.com/charmbracelet/lipgloss"
)

var (
	colorBeer    = lipgloss.Color("#F5A623") // amber
	colorGreen   = lipgloss.Color("#27C93F")
	colorRed     = lipgloss.Color("#FF5F56")
	colorMuted   = lipgloss.Color("#626262")
	colorTitle   = lipgloss.Color("#FFFACD")
	colorBorder  = lipgloss.Color("#3C3C3C")

	styleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorTitle).
			Padding(0, 1)

	styleBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder)

	styleSucceeded = lipgloss.NewStyle().Foreground(colorGreen)
	styleFailed    = lipgloss.NewStyle().Foreground(colorRed)
	styleMuted     = lipgloss.NewStyle().Foreground(colorMuted)
	styleBeer      = lipgloss.NewStyle().Foreground(colorBeer)
)

// phaseIcon returns a short status icon for a package phase.
func phaseIcon(p brew.Phase) string {
	switch p {
	case brew.PhaseQueued:
		return styleMuted.Render("·")
	case brew.PhaseDownload:
		return styleBeer.Render("↓")
	case brew.PhaseInstall:
		return styleBeer.Render("⚙")
	case brew.PhaseCleanup:
		return styleMuted.Render("✦")
	case brew.PhaseSucceeded:
		return styleSucceeded.Render("✓")
	case brew.PhaseFailed:
		return styleFailed.Render("✗")
	default:
		return " "
	}
}

func phaseLabel(p brew.Phase) string {
	switch p {
	case brew.PhaseQueued:
		return styleMuted.Render("queued")
	case brew.PhaseDownload:
		return styleBeer.Render("downloading")
	case brew.PhaseInstall:
		return styleBeer.Render("installing")
	case brew.PhaseCleanup:
		return styleMuted.Render("cleanup")
	case brew.PhaseSucceeded:
		return styleSucceeded.Render("done")
	case brew.PhaseFailed:
		return styleFailed.Render("failed")
	default:
		return ""
	}
}

func countByPhase(states map[brew.PackageID]PackageState) (done, failed, active int) {
	for _, s := range states {
		switch s.Phase {
		case brew.PhaseSucceeded:
			done++
		case brew.PhaseFailed:
			failed++
		case brew.PhaseDownload, brew.PhaseInstall, brew.PhaseCleanup:
			active++
		}
	}
	return
}

// header renders a shared top bar used by most themes.
func header(total, done, failed int) string {
	title := styleTitle.Render("🍺 brewlove")
	stats := fmt.Sprintf("%s  %s  %s",
		styleBeer.Render(fmt.Sprintf("%d total", total)),
		styleSucceeded.Render(fmt.Sprintf("%d done", done)),
		styleFailed.Render(fmt.Sprintf("%d failed", failed)),
	)
	return lipgloss.JoinHorizontal(lipgloss.Center, title, "   ", stats)
}

// packageRows renders the package list section.
func packageRows(m Model, maxRows int) string {
	states := m.PackageStates()
	var rows []string
	for i, pkg := range m.Packages() {
		if i >= maxRows {
			rows = append(rows, styleMuted.Render(fmt.Sprintf("  … and %d more", len(m.Packages())-maxRows)))
			break
		}
		id := brew.PackageID{Kind: pkg.Kind, Name: pkg.Name}
		state, ok := states[id]
		phase := brew.PhaseQueued
		if ok {
			phase = state.Phase
		}
		row := fmt.Sprintf("  %s  %-30s  %s → %s  %s",
			phaseIcon(phase),
			pkg.Name,
			styleMuted.Render(pkg.InstalledVsn),
			styleBeer.Render(pkg.CurrentVersion),
			phaseLabel(phase),
		)
		rows = append(rows, row)
	}
	return strings.Join(rows, "\n")
}
