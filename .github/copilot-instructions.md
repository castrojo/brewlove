# brewlove

A [Charm](https://charm.sh) TUI cover over `brew upgrade` — makes Homebrew upgrades look great.

## Commands

```bash
go build -o brewlove .   # build
go run . [package]        # run (upgrades all, or one package)
go run . --dry-run        # preview without upgrading
go run . --theme minimal  # pick a theme
go test ./...             # run tests
go test ./brew/...        # test only the brew package
```

## Architecture

**State machine** (`model.go`): `fetching → confirming → upgrading → done | done_with_errors | cancelled | error`

- `brew/outdated.go` — runs `brew outdated --json=v2`, parses stdout only (stderr has noise)
- `brew/upgrade.go` — runs `brew upgrade`, merges stdout+stderr concurrently, streams lines as `tea.Msg`
- `brew/parser.go` — converts brew output lines into `PackageEvent{ID, Phase}` (coarse phases: queued/downloading/installing/cleanup/succeeded/failed — no percentages, brew doesn't expose them)
- `themes/theme.go` — `Theme` interface: `View(Model) string`. All themes are pure functions; no side effects
- `model.go` — `Model` struct implements `themes.Model` interface; `Update` is the state machine

**Per-package identity** is keyed by `brew.PackageID{Kind, Name}` (formula vs cask), not name alone.

**Streaming**: brew output is read from both stdout+stderr concurrently into a channel; each line arrives as a `brew.LineMsg`. The model appends to `log []string` and calls `brew.ParseLine` to update per-package phase.

**Process cancellation**: upgrade runs with a `context.WithCancel`; `q`/`ctrl+c` calls `cancel()` before `tea.Quit`.

## Themes

| Name | Description |
|---|---|
| `dashboard` | Full-screen: package list pane + live log pane (default) |
| `retro` | ASCII borders, old-school package manager feel |
| `minimal` | Single-line spinner with current package + counts |
| `log` | Raw brew output styled in a scrollable viewport |

Add a theme by implementing `themes.Theme` in `themes/<name>.go` and registering it in `themes.Available()`.

## GNOME Mode (`--theme gnome`)

Designed to be called from the Bazaar app store (dakota issue #609) as a `before-transaction` hook for brew-managed packages featured in the curated config.

**Launch flow:**
1. `scripts/bazaar-hook.sh` receives Bazaar hook env vars
2. On `action` stage: calls `scripts/brewlove-gnome <pkg>` — blocks until complete
3. On `teardown` stage: echoes `deny` to prevent flatpak transaction (brew handled it)

**Terminal sizing — two terminals only:**
- **Ghostty**: launcher uses `--window-width=630 --window-height=280 --font-size=16` (pixel sizing)
- **Ptyxis**: no geometry CLI flags exist; brewlove emits xterm resize escape `\033[8;12;64t` from inside `GnomeTheme.Init()`

**Accent color:** Read once at startup via `gsettings get org.gnome.desktop.interface accent-color`, then watched live via `gsettings monitor` subprocess streaming `brew.AccentColorMsg` into the Bubbletea loop. Re-subscribes after each change. GNOME 47+ named colors mapped to hex in `brew/accentcolor.go`.

**`--yes` flag:** Skips the confirmation screen. Always set by `brewlove-gnome` so the user doesn't see a confirm dialog after already clicking "Install" in Bazaar.

**Adding brew-managed apps to the hook:** Edit the `appid_to_brew_pkg()` function in `scripts/bazaar-hook.sh` and add the appid regex to the bazaar main config yaml `check-appid-regex` field.

## Key conventions

- Themes are pure `View(Model) string` — no state, no side effects. Exceptions: `MinimalTheme` holds spinner frame, `GnomeTheme` holds pulse frame — both export `Tick()` driven by their respective `tea.Msg` types.
- Never parse brew output for percentage progress — it doesn't exist. Use phase transitions only.
- `brew.Outdated` uses stdout-only (`cmd.Output()`); `brew.Upgrade` drains both pipes concurrently to avoid blocking.
- Terminal launcher (`scripts/brewlove-gnome`) supports **Ghostty and Ptyxis only**. No other terminals.
