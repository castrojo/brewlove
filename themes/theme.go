package themes

import (
	"github.com/castrojo/brewlove/brew"
	tea "github.com/charmbracelet/bubbletea"
)

// PackageState is the per-package rendering state held in the Model.
type PackageState struct {
	Pkg   brew.Package
	Phase brew.Phase
}

// Model is the subset of the top-level model that themes need to render.
// Themes must not depend on unexported model fields.
type Model interface {
	Packages() []brew.Package
	PackageStates() map[brew.PackageID]PackageState
	CurrentLog() []string
	Width() int
	Height() int
	AccentColor() brew.AccentColor
}

// Theme renders the upgrading screen given the current model state.
// It is a pure function — no side effects.
type Theme interface {
	Name() string
	View(m Model) string
	// Init returns any startup Cmds the theme needs (e.g. tick for animations).
	Init() tea.Cmd
}

// Available returns all built-in themes keyed by name.
func Available() map[string]Theme {
	return map[string]Theme{
		"dashboard": Dashboard(),
		"retro":     Retro(),
		"minimal":   Minimal(),
		"log":       Log(),
		"gnome":     Gnome(),
	}
}

// Get returns the named theme, falling back to Dashboard if unknown.
func Get(name string) Theme {
	if t, ok := Available()[name]; ok {
		return t
	}
	return Dashboard()
}
