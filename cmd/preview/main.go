// preview renders theme(s) with sample data and prints to stdout.
// No TTY required — useful for CI, screenshots, and ujust selection.
//
// Usage:
//
//	go run ./cmd/preview          — all themes
//	go run ./cmd/preview gnome    — single theme
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/castrojo/brewlove/brew"
	"github.com/castrojo/brewlove/themes"
)

// mockModel satisfies themes.Model with realistic sample data.
type mockModel struct {
	pkgs   []brew.Package
	states map[brew.PackageID]themes.PackageState
	log    []string
}

func (m mockModel) Packages() []brew.Package                              { return m.pkgs }
func (m mockModel) PackageStates() map[brew.PackageID]themes.PackageState { return m.states }
func (m mockModel) CurrentLog() []string                                  { return m.log }
func (m mockModel) Width() int                                            { return 72 }
func (m mockModel) Height() int                                           { return 24 }
func (m mockModel) AccentColor() brew.AccentColor                         { return brew.ReadAccentColor() }

func main() {
	pkgs := []brew.Package{
		{Name: "git", InstalledVsn: "2.44.0", CurrentVersion: "2.45.0", Kind: brew.KindFormula},
		{Name: "node", InstalledVsn: "20.11.0", CurrentVersion: "22.2.0", Kind: brew.KindFormula},
		{Name: "just", InstalledVsn: "1.25.0", CurrentVersion: "1.27.0", Kind: brew.KindFormula},
		{Name: "goose-linux", InstalledVsn: "3.20.0", CurrentVersion: "3.21.0", Kind: brew.KindFormula},
		{Name: "visual-studio-code", InstalledVsn: "1.89.0", CurrentVersion: "1.90.0", Kind: brew.KindCask},
	}

	states := map[brew.PackageID]themes.PackageState{
		{Kind: brew.KindFormula, Name: "git"}:              {Pkg: pkgs[0], Phase: brew.PhaseSucceeded},
		{Kind: brew.KindFormula, Name: "node"}:             {Pkg: pkgs[1], Phase: brew.PhaseInstall},
		{Kind: brew.KindFormula, Name: "just"}:             {Pkg: pkgs[2], Phase: brew.PhaseDownload},
		{Kind: brew.KindFormula, Name: "goose-linux"}:      {Pkg: pkgs[3], Phase: brew.PhaseQueued},
		{Kind: brew.KindCask, Name: "visual-studio-code"}:  {Pkg: pkgs[4], Phase: brew.PhaseQueued},
	}

	logLines := []string{
		"==> Upgrading git 2.44.0 -> 2.45.0",
		"==> Downloading https://ghcr.io/v2/homebrew/core/git/blobs/sha256:abc",
		"Already downloaded: /Users/jorge/Library/Caches/Homebrew/downloads/git",
		"==> Upgrading node 20.11.0 -> 22.2.0",
		"==> Installing node",
		"==> Upgrading just 1.25.0 -> 1.27.0",
		"==> Downloading https://ghcr.io/v2/homebrew/core/just/blobs/sha256:def",
	}

	m := mockModel{pkgs: pkgs, states: states, log: logLines}

	all := []themes.Theme{
		themes.Dashboard(),
		themes.Minimal(),
		themes.Retro(),
		themes.Log(),
		themes.Gnome(),
	}

	// Filter to a single theme if one was passed as an argument.
	filter := ""
	if len(os.Args) > 1 {
		filter = strings.ToLower(os.Args[1])
	}

	sep := strings.Repeat("─", 72)
	for _, t := range all {
		if filter != "" && t.Name() != filter {
			continue
		}
		fmt.Printf("\n%s\n  ▶  theme: %s\n%s\n\n", sep, t.Name(), sep)
		fmt.Println(t.View(m))
	}
}
