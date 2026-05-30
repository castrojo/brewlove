package brew

import "testing"

func TestParseLineDownload(t *testing.T) {
	ev := ParseLine("==> Downloading https://ghcr.io/v2/homebrew/core/git/blobs/sha256:abc")
	if ev == nil {
		t.Fatal("expected event, got nil")
	}
	if ev.Phase != PhaseDownload {
		t.Errorf("phase = %q, want %q", ev.Phase, PhaseDownload)
	}
	if ev.ID.Name != "git" {
		t.Errorf("name = %q, want %q", ev.ID.Name, "git")
	}
}

func TestParseLineInstalling(t *testing.T) {
	ev := ParseLine("==> Installing git")
	if ev == nil {
		t.Fatal("expected event, got nil")
	}
	if ev.Phase != PhaseInstall {
		t.Errorf("phase = %q, want %q", ev.Phase, PhaseInstall)
	}
	if ev.ID.Name != "git" {
		t.Errorf("name = %q, want %q", ev.ID.Name, "git")
	}
}

func TestParseLineUpgrading(t *testing.T) {
	ev := ParseLine("==> Upgrading node")
	if ev == nil {
		t.Fatal("expected event, got nil")
	}
	if ev.Phase != PhaseInstall {
		t.Errorf("phase = %q, want %q", ev.Phase, PhaseInstall)
	}
	if ev.ID.Name != "node" {
		t.Errorf("name = %q, want %q", ev.ID.Name, "node")
	}
}

func TestParseLineTapPath(t *testing.T) {
	// Tap-qualified name: "==> Installing homebrew/core/git" → name = "git"
	ev := ParseLine("==> Installing homebrew/core/git")
	if ev == nil {
		t.Fatal("expected event, got nil")
	}
	if ev.ID.Name != "git" {
		t.Errorf("name = %q, want %q", ev.ID.Name, "git")
	}
}

func TestParseLineError(t *testing.T) {
	ev := ParseLine("Error: git: some reason it failed")
	if ev == nil {
		t.Fatal("expected event, got nil")
	}
	if ev.Phase != PhaseFailed {
		t.Errorf("phase = %q, want %q", ev.Phase, PhaseFailed)
	}
	if ev.ID.Name != "git" {
		t.Errorf("name = %q, want %q", ev.ID.Name, "git")
	}
}

func TestParseLineUnrelated(t *testing.T) {
	unrelated := []string{
		"Already up-to-date.",
		"",
		"   some random output",
		"Pruning outdated kegs...",
	}
	for _, line := range unrelated {
		if ev := ParseLine(line); ev != nil {
			t.Errorf("line %q: expected nil, got %+v", line, ev)
		}
	}
}
