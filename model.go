package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/castrojo/brewlove/brew"
	"github.com/castrojo/brewlove/themes"
	tea "github.com/charmbracelet/bubbletea"
)

// AppState is the top-level state machine for the TUI.
type AppState int

const (
	StateFetching   AppState = iota // running brew outdated
	StateConfirming                 // showing outdated list, waiting for user
	StateUpgrading                  // brew upgrade running
	StateDone                       // all done, show summary
	StateDoneErrors                 // done but some packages failed
	StateCancelled                  // user quit mid-run
	StateError                      // fatal error
)

// Model is the single source of truth for the entire TUI.
type Model struct {
	// Config
	pkg       string
	dryRun    bool
	noConfirm bool
	theme     themes.Theme

	// Runtime
	state     AppState
	packages  []brew.Package
	pkgStates map[brew.PackageID]themes.PackageState
	log       []string
	err       error
	startedAt time.Time
	elapsed   time.Duration

	// Terminal size
	width  int
	height int

	// GNOME accent color (updated live via gsettings monitor)
	accentColor brew.AccentColor

	// Cancellation
	cancel context.CancelFunc
}

// Implement themes.Model interface.
func (m Model) Packages() []brew.Package                              { return m.packages }
func (m Model) PackageStates() map[brew.PackageID]themes.PackageState { return m.pkgStates }
func (m Model) CurrentLog() []string                                  { return m.log }
func (m Model) Width() int                                            { return m.width }
func (m Model) Height() int                                           { return m.height }
func (m Model) AccentColor() brew.AccentColor                         { return m.accentColor }

func initialModel(pkg, themeName string, dryRun, noConfirm bool) Model {
	return Model{
		pkg:       pkg,
		dryRun:    dryRun,
		noConfirm: noConfirm,
		theme:     themes.Get(themeName),
		state:       StateFetching,
		pkgStates:   make(map[brew.PackageID]themes.PackageState),
		accentColor: brew.ReadAccentColor(),
		width:       80,
		height:      24,
	}
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{
		m.theme.Init(),
		fetchOutdated(m.pkg),
	}
	// Watch GNOME accent color live only when using the gnome theme.
	// Uses background context — the watch subprocess exits when brewlove does.
	if m.theme.Name() == "gnome" {
		cmds = append(cmds, brew.WatchAccentColor(context.Background()))
	}
	return tea.Batch(cmds...)
}

// --- Messages ---

type outdatedMsg struct{ pkgs []brew.Package }
type fetchErrMsg struct{ err error }
type upgradeLineMsg = brew.LineMsg
type upgradeExitMsg = brew.ExitMsg

// --- Commands ---

func fetchOutdated(pkg string) tea.Cmd {
	return func() tea.Msg {
		pkgs, err := brew.Outdated(pkg)
		if err != nil {
			return fetchErrMsg{err: err}
		}
		return outdatedMsg{pkgs: pkgs}
	}
}

func startUpgrade(ctx context.Context, pkg string, dryRun bool) tea.Cmd {
	return brew.Upgrade(ctx, pkg, dryRun)
}

// --- Update ---

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			if m.cancel != nil {
				m.cancel()
			}
			m.state = StateCancelled
			return m, tea.Batch(tea.Quit, oscProgressClear())
		case "enter":
			if m.state == StateConfirming {
				ctx, cancel := context.WithCancel(context.Background())
				m.cancel = cancel
				m.state = StateUpgrading
				m.startedAt = time.Now()
				// Initialise all packages as queued
				for _, p := range m.packages {
					id := brew.PackageID{Kind: p.Kind, Name: p.Name}
					m.pkgStates[id] = themes.PackageState{Pkg: p, Phase: brew.PhaseQueued}
				}
				return m, tea.Batch(startUpgrade(ctx, m.pkg, m.dryRun), oscIndeterminate())
			}
		case "n":
			if m.state == StateConfirming {
				m.state = StateCancelled
				return m, tea.Quit
			}
		}

	case outdatedMsg:
		m.packages = msg.pkgs
		if len(m.packages) == 0 {
			m.state = StateDone
			return m, tea.Quit
		}
		// --no-confirm (bazaar mode): skip the confirmation screen
		if m.noConfirm || m.dryRun {
			if m.dryRun {
				m.state = StateConfirming
				return m, nil
			}
			ctx, cancel := context.WithCancel(context.Background())
			m.cancel = cancel
			m.state = StateUpgrading
			m.startedAt = time.Now()
			for _, p := range m.packages {
				id := brew.PackageID{Kind: p.Kind, Name: p.Name}
				m.pkgStates[id] = themes.PackageState{Pkg: p, Phase: brew.PhaseQueued}
			}
			return m, tea.Batch(startUpgrade(ctx, m.pkg, false), oscIndeterminate())
		}
		m.state = StateConfirming
		return m, nil

	case fetchErrMsg:
		m.err = msg.err
		m.state = StateError
		return m, tea.Quit

	case upgradeLineMsg:
		m.log = append(m.log, msg.Line)
		cmds := []tea.Cmd{msg.Next}
		if ev := brew.ParseLine(msg.Line); ev != nil {
			existing := m.pkgStates[ev.ID]
			existing.Phase = ev.Phase
			m.pkgStates[ev.ID] = existing
			if ev.Phase == brew.PhaseSucceeded {
				done, _, _ := countByPhase(m.pkgStates)
				cmds = append(cmds, oscProgressSet(done, len(m.packages)))
			}
		}
		return m, tea.Batch(cmds...)

	case upgradeExitMsg:
		m.elapsed = time.Since(m.startedAt)
		// Mark any still-running packages as succeeded
		for id, s := range m.pkgStates {
			if s.Phase != brew.PhaseFailed && s.Phase != brew.PhaseSucceeded {
				s.Phase = brew.PhaseSucceeded
				m.pkgStates[id] = s
			}
		}
		var oscCmd tea.Cmd
		if msg.Err != nil && m.state != StateCancelled {
			hasFailed := false
			for _, s := range m.pkgStates {
				if s.Phase == brew.PhaseFailed {
					hasFailed = true
					break
				}
			}
			if hasFailed {
				m.state = StateDoneErrors
				oscCmd = oscProgressError()
			} else {
				m.err = msg.Err
				m.state = StateError
				oscCmd = oscProgressError()
			}
		} else {
			m.state = StateDone
			oscCmd = oscProgressClear()
		}
		return m, tea.Batch(tea.Quit, oscCmd)

	case brew.AccentColorMsg:
		m.accentColor = msg.Color
		// Re-subscribe for the next color change using a background context.
		// The watch goroutine exits naturally when the process does.
		return m, brew.ReWatchAccentColor(context.Background())

	case themes.GnomeTickMsg:
		if g, ok := m.theme.(*themes.GnomeTheme); ok {
			g.Tick()
		}
		return m, themes.GnomeTickCmd()

	case themes.TickMsg:
		if t, ok := m.theme.(*themes.MinimalTheme); ok {
			t.Tick()
		}
		return m, themes.TickCmd()
	}

	return m, nil
}


// --- View ---

func (m Model) View() string {
	switch m.state {
	case StateFetching:
		return styleSpinner() + "  Checking for outdated packages…"

	case StateConfirming:
		return confirmView(m)

	case StateUpgrading:
		return m.theme.View(m)

	case StateDone:
		return doneView(m, false)

	case StateDoneErrors:
		return doneView(m, true)

	case StateCancelled:
		return styleMuted.Render("\n  Cancelled.\n")

	case StateError:
		if m.err != nil {
			return styleFailed.Render("\n  Error: " + m.err.Error() + "\n")
		}
		return styleFailed.Render("\n  An unknown error occurred.\n")
	}
	return ""
}

func styleSpinner() string {
	return styleBeer.Render("⠋")
}

func confirmView(m Model) string {
	var sb strings.Builder
	sb.WriteString(styleTitle.Render("🍺 brewlove") + "\n\n")
	sb.WriteString(styleBeer.Render(fmt.Sprintf("  %d package(s) will be upgraded:\n\n", len(m.packages))))
	for _, p := range m.packages {
		kind := ""
		if p.Kind == brew.KindCask {
			kind = styleMuted.Render(" (cask)")
		}
		sb.WriteString(fmt.Sprintf("    %-28s %s → %s%s\n",
			p.Name,
			styleMuted.Render(p.InstalledVsn),
			styleBeer.Render(p.CurrentVersion),
			kind,
		))
	}
	sb.WriteString("\n")
	if m.dryRun {
		sb.WriteString(styleMuted.Render("  [dry-run]  press enter to simulate, q to quit\n"))
	} else {
		sb.WriteString(styleMuted.Render("  press enter to upgrade, n/q to quit\n"))
	}
	return sb.String()
}

func doneView(m Model, hasErrors bool) string {
	done, failed, _ := countByPhase(m.pkgStates)
	var sb strings.Builder
	sb.WriteString("\n")
	sb.WriteString(styleTitle.Render("🍺 brewlove") + "  ")
	if hasErrors {
		sb.WriteString(styleFailed.Render("Done with errors"))
	} else {
		sb.WriteString(styleSucceeded.Render("All done!"))
	}
	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("  %s  upgraded   %s  failed   %s\n",
		styleSucceeded.Render(fmt.Sprintf("%d", done)),
		styleFailed.Render(fmt.Sprintf("%d", failed)),
		styleMuted.Render(fmt.Sprintf("elapsed: %s", m.elapsed.Round(time.Second))),
	))
	if hasErrors {
		sb.WriteString("\n  Failed packages:\n")
		for id, s := range m.pkgStates {
			if s.Phase == brew.PhaseFailed {
				sb.WriteString(styleFailed.Render("    ✗ " + id.Name + "\n"))
			}
		}
	}
	sb.WriteString("\n")
	return sb.String()
}

func countByPhase(states map[brew.PackageID]themes.PackageState) (done, failed, active int) {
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
