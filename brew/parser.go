package brew

import "strings"

// Phase represents a coarse step in a package's upgrade lifecycle.
type Phase string

const (
	PhaseQueued     Phase = "queued"
	PhaseDownload   Phase = "downloading"
	PhaseInstall    Phase = "installing"
	PhaseCleanup    Phase = "cleanup"
	PhaseSucceeded  Phase = "succeeded"
	PhaseFailed     Phase = "failed"
)

// PackageEvent is emitted when a brew output line changes a package's phase.
type PackageEvent struct {
	ID    PackageID
	Phase Phase
}

// ParseLine attempts to extract a PackageEvent from a single brew output line.
// Returns nil when the line doesn't map to a phase transition.
func ParseLine(line string) *PackageEvent {
	line = strings.TrimSpace(line)

	// ==> Downloading https://.../<name>-<version>...
	if after, ok := cutPrefix(line, "==> Downloading"); ok {
		if name := packageNameFromURL(after); name != "" {
			return &PackageEvent{ID: PackageID{Kind: KindFormula, Name: name}, Phase: PhaseDownload}
		}
	}

	// ==> Installing <name>
	// ==> Installing <tap>/<name>
	if after, ok := cutPrefix(line, "==> Installing"); ok {
		name := lastName(strings.TrimSpace(after))
		if name != "" {
			return &PackageEvent{ID: PackageID{Kind: KindFormula, Name: name}, Phase: PhaseInstall}
		}
	}

	// ==> Upgrading <name>
	if after, ok := cutPrefix(line, "==> Upgrading"); ok {
		name := lastName(strings.TrimSpace(after))
		if name != "" {
			return &PackageEvent{ID: PackageID{Kind: KindFormula, Name: name}, Phase: PhaseInstall}
		}
	}

	// ==> Casks being upgraded: <name> ...
	if after, ok := cutPrefix(line, "==> Upgrading Cask"); ok {
		name := strings.TrimSpace(after)
		if name != "" {
			return &PackageEvent{ID: PackageID{Kind: KindCask, Name: name}, Phase: PhaseInstall}
		}
	}

	// Error: <name>: ...
	if after, ok := cutPrefix(line, "Error:"); ok {
		name := packageNameFromError(after)
		if name != "" {
			return &PackageEvent{ID: PackageID{Kind: KindFormula, Name: name}, Phase: PhaseFailed}
		}
	}

	return nil
}

func cutPrefix(s, prefix string) (string, bool) {
	if strings.HasPrefix(s, prefix) {
		return s[len(prefix):], true
	}
	return "", false
}

// lastName returns the last path component, e.g. "tap/name" → "name".
func lastName(s string) string {
	parts := strings.Split(s, "/")
	return strings.Fields(parts[len(parts)-1])[0]
}

func packageNameFromURL(url string) string {
	url = strings.TrimSpace(url)
	// GHCR URLs (modern brew): https://ghcr.io/v2/homebrew/core/<name>/blobs/sha256:...
	//                          https://ghcr.io/v2/homebrew/core/<name>/manifests/<version>
	for _, marker := range []string{"/blobs/", "/manifests/"} {
		if idx := strings.Index(url, marker); idx != -1 {
			prefix := url[:idx]
			parts := strings.Split(prefix, "/")
			if len(parts) > 0 {
				return parts[len(parts)-1]
			}
		}
	}
	// Legacy bottle URLs: https://.../git-2.45.0.bottle.tar.gz
	parts := strings.Split(url, "/")
	if len(parts) == 0 {
		return ""
	}
	file := parts[len(parts)-1]
	// Find first dash followed by a digit (start of version)
	for i := 0; i < len(file)-1; i++ {
		if file[i] == '-' && file[i+1] >= '0' && file[i+1] <= '9' {
			return file[:i]
		}
	}
	if idx := strings.Index(file, "."); idx != -1 {
		return file[:idx]
	}
	return file
}

func packageNameFromError(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.Index(s, ":"); idx != -1 {
		return strings.TrimSpace(s[:idx])
	}
	return ""
}
