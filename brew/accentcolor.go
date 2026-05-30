package brew

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// AccentColor holds a GNOME accent color as a Lip Gloss color value.
type AccentColor struct {
	Name string
	Hex  lipgloss.Color
}

// AccentColorMsg is sent when the GNOME accent color changes.
type AccentColorMsg struct{ Color AccentColor }

// gnomeAccentHex maps GNOME 47+ named accent colors to their hex values.
var gnomeAccentHex = map[string]string{
	"blue":   "#3584e4",
	"teal":   "#2190a4",
	"green":  "#3a944a",
	"yellow": "#c88800",
	"orange": "#e66100",
	"red":    "#e01b24",
	"pink":   "#e04d9f",
	"purple": "#9141ac",
	"slate":  "#6f8396",
	"indigo": "#6155a6",
}

// DefaultAccentColor is used when GNOME accent color cannot be read.
var DefaultAccentColor = AccentColor{Name: "blue", Hex: "#3584e4"}

// ReadAccentColor reads the current GNOME accent color once.
func ReadAccentColor() AccentColor {
	out, err := exec.Command("gsettings", "get", "org.gnome.desktop.interface", "accent-color").Output()
	if err != nil {
		return DefaultAccentColor
	}
	return parseAccentColor(strings.TrimSpace(string(out)))
}

func parseAccentColor(raw string) AccentColor {
	// gsettings returns 'blue' with single quotes
	name := strings.Trim(raw, "'")
	if hex, ok := gnomeAccentHex[name]; ok {
		return AccentColor{Name: name, Hex: lipgloss.Color(hex)}
	}
	return DefaultAccentColor
}

// WatchAccentColor monitors gsettings for accent color changes and sends
// AccentColorMsg to the Bubbletea program whenever the value changes.
// Call this once from model.Init(); it runs until ctx is cancelled.
func WatchAccentColor(ctx context.Context) tea.Cmd {
	return func() tea.Msg {
		cmd := exec.CommandContext(ctx, "gsettings", "monitor",
			"org.gnome.desktop.interface", "accent-color")
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return nil
		}
		if err := cmd.Start(); err != nil {
			return nil
		}
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			line := sc.Text()
			// Output format: "accent-color: 'blue'"
			if idx := strings.Index(line, ":"); idx != -1 {
				val := strings.TrimSpace(line[idx+1:])
				return AccentColorMsg{Color: parseAccentColor(val)}
			}
		}
		_ = cmd.Wait()
		return fmt.Errorf("gsettings monitor exited")
	}
}

// reWatchAccentColor re-subscribes after each AccentColorMsg so the watch
// loop continues. Returns a Cmd that yields the next AccentColorMsg.
func ReWatchAccentColor(ctx context.Context) tea.Cmd {
	return WatchAccentColor(ctx)
}
