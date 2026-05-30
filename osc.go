// osc.go — OSC 9;4 terminal progress integration.
//
// Both Ghostty and Ptyxis (VTE) implement the ConEmu OSC 9;4 progress report.
// VTE explicitly rejects BEL-terminated sequences for this OSC, so we use
// the ST terminator (\033\) instead of BEL (\007) — valid in both terminals.
//
// References:
//   Ghostty:  src/terminal/osc.zig (ProgressReport)
//   VTE:      src/vteseq.cc (Terminal::conemu_extension, case 4)
//   ConEmu:   https://conemu.github.io/en/AnsiEscapeCodes.html#ConEmu_specific_OSC

package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// OSC 9;4 progress states, matching both Ghostty and VTE.
const (
	oscStateRemove        = 0 // clear the progress indicator
	oscStateSet           = 1 // normal progress — value is 0-100
	oscStateError         = 2 // error / failed — VTE maps this to unset termprop
	oscStateIndeterminate = 3 // spinning / busy indicator, no value
)

// oscProgress emits \033]9;4;<state>;<value>ST to the terminal.
// Ghostty renders this on the window border; Ptyxis (VTE) surfaces it via
// the VTE_PROPERTY_ID_PROGRESS_HINT/VALUE termprops (shown in the tab).
func oscProgress(state, value int) tea.Cmd {
	return func() tea.Msg {
		fmt.Printf("\033]9;4;%d;%d\033\\", state, value)
		return nil
	}
}

// oscIndeterminate shows a spinning busy indicator (no percentage).
func oscIndeterminate() tea.Cmd {
	return oscProgress(oscStateIndeterminate, 0)
}

// oscProgressSet shows a filled progress bar at done/total percent.
func oscProgressSet(done, total int) tea.Cmd {
	if total == 0 {
		return oscIndeterminate()
	}
	return oscProgress(oscStateSet, done*100/total)
}

// oscProgressClear removes the progress indicator.
func oscProgressClear() tea.Cmd {
	return oscProgress(oscStateRemove, 0)
}

// oscProgressError signals a failed/errored run.
func oscProgressError() tea.Cmd {
	return oscProgress(oscStateError, 100)
}
