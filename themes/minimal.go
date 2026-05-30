package themes

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// GnomeDialogCols and GnomeDialogRows are the terminal dimensions brewlove
// requests when running in GNOME mode. These match GNOME Software's progress
// popup at 16pt monospace (~9.6px wide, ~20px tall per cell):
//   560px / 9.6 ≈ 58 cols, 240px / 20 ≈ 12 rows (with padding)
const (
	GnomeDialogCols = 64
	GnomeDialogRows = 12
)

// GnomeTickMsg drives the pulsing progress bar in the gnome theme.
type GnomeTickMsg time.Time

// GnomeTickCmd returns the next gnome tick command.
func GnomeTickCmd() tea.Cmd {
	return tea.Tick(120*time.Millisecond, func(t time.Time) tea.Msg {
		return GnomeTickMsg(t)
	})
}

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

type TickMsg time.Time

// TickCmd returns the next tick command.
func TickCmd() tea.Cmd {
	return tea.Tick(80*time.Millisecond, func(ti time.Time) tea.Msg {
		return TickMsg(ti)
	})
}

// MinimalTheme is exported so model.go can call Tick() on it.
type MinimalTheme struct {
	frame int
}

func Minimal() Theme { return &MinimalTheme{} }

func (t *MinimalTheme) Name() string { return "minimal" }

func (t *MinimalTheme) Init() tea.Cmd {
	return TickCmd()
}

func (t *MinimalTheme) View(m Model) string {
	done, failed, active := countByPhase(m.PackageStates())
	total := len(m.Packages())

	spin := styleBeer.Render(spinnerFrames[t.frame%len(spinnerFrames)])

	// Find the active package name
	activeName := ""
	for _, s := range m.PackageStates() {
		switch s.Phase {
		case "downloading", "installing", "cleanup":
			activeName = s.Pkg.Name
		}
	}

	var line string
	if activeName != "" {
		line = fmt.Sprintf("%s  %s  %d/%d  done: %s  failed: %s",
			spin,
			styleBeer.Render(activeName),
			done+failed, total,
			styleSucceeded.Render(fmt.Sprintf("%d", done)),
			styleFailed.Render(fmt.Sprintf("%d", failed)),
		)
		_ = active
	} else {
		line = fmt.Sprintf("%s  upgrading…  %d/%d", spin, done+failed, total)
	}

	hint := styleMuted.Render("  q  quit")
	return strings.Join([]string{
		styleTitle.Render("🍺 brewlove"),
		line,
		hint,
	}, "\n")
}

// Tick advances the spinner frame — call from Update on TickMsg.
func (t *MinimalTheme) Tick() {
	t.frame++
}

var _ Theme = &MinimalTheme{}

// ResetSpinner resets spinner frame to 0 (used in tests).
func (t *MinimalTheme) ResetSpinner() { t.frame = 0 }

// suppress unused import (lipgloss styles come from shared.go in same package).
var _ = lipgloss.NewStyle
