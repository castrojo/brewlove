package brew

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

// Kind distinguishes Homebrew formulae from casks.
type Kind string

const (
	KindFormula Kind = "formula"
	KindCask    Kind = "cask"
)

// Package is a single outdated item returned by brew outdated --json=v2.
type Package struct {
	Name           string `json:"name"`
	InstalledVsn   string `json:"installed_versions"`
	CurrentVersion string `json:"current_version"`
	Kind           Kind
}

// PackageID is the stable identity key used in Model's state map.
type PackageID struct {
	Kind Kind
	Name string
}

func (p PackageID) String() string {
	return fmt.Sprintf("%s/%s", p.Kind, p.Name)
}

type outdatedJSON struct {
	Formulae []struct {
		Name               string   `json:"name"`
		InstalledVersions  []string `json:"installed_versions"`
		CurrentVersion     string   `json:"current_version"`
	} `json:"formulae"`
	Casks []struct {
		Token          string `json:"token"`
		InstalledVsns  string `json:"installed_versions"`
		CurrentVersion string `json:"current_version"`
	} `json:"casks"`
}

// Outdated runs `brew outdated --json=v2` and returns the list.
// Stderr is discarded (brew emits hints/noise there).
func Outdated(pkg string) ([]Package, error) {
	args := []string{"outdated", "--json=v2"}
	if pkg != "" {
		args = append(args, pkg)
	}
	cmd := exec.Command("brew", args...)
	out, err := cmd.Output() // only stdout
	if err != nil {
		// exit 1 from brew outdated can still mean valid JSON with results
		if _, ok := err.(*exec.ExitError); !ok {
			return nil, fmt.Errorf("brew outdated: %w", err)
		}
	}

	var raw outdatedJSON
	if err := json.Unmarshal(out, &raw); err != nil {
		return nil, fmt.Errorf("parse brew outdated output: %w", err)
	}

	var pkgs []Package
	for _, f := range raw.Formulae {
		installed := ""
		if len(f.InstalledVersions) > 0 {
			installed = f.InstalledVersions[0]
		}
		pkgs = append(pkgs, Package{
			Name:           f.Name,
			InstalledVsn:   installed,
			CurrentVersion: f.CurrentVersion,
			Kind:           KindFormula,
		})
	}
	for _, c := range raw.Casks {
		pkgs = append(pkgs, Package{
			Name:           c.Token,
			InstalledVsn:   c.InstalledVsns,
			CurrentVersion: c.CurrentVersion,
			Kind:           KindCask,
		})
	}
	return pkgs, nil
}
