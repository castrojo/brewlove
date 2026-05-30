#!/usr/bin/env bash
# bazaar-hook.sh — Bazaar before-transaction hook for brew-managed packages.
#
# Intercepts install/update transactions for apps managed via Homebrew
# (featured in the Bazaar curated config) and runs brewlove instead.
#
# Register in bazaar main config yaml:
#
#   hooks:
#     - id: brewlove-upgrade
#       when: before-transaction
#       check-appid-regex: '^(io\.code\.vscode|com\.github\.copilot|.*brew.*)$'
#       shell: /usr/lib/brewlove/bazaar-hook.sh
#
# Environment variables provided by Bazaar (relevant ones):
#   BAZAAR_HOOK_STAGE      — setup | action | teardown | ...
#   BAZAAR_TS_TYPE         — install | update | removal
#   BAZAAR_TS_APPID        — the app being transacted

set -euo pipefail

BREWLOVE_GNOME="${BREWLOVE_GNOME_BIN:-/usr/lib/brewlove/brewlove-gnome}"

# Map Bazaar appids to Homebrew package names.
# Extend this as more brew-managed apps are added to the curated config.
appid_to_brew_pkg() {
  case "$1" in
    io.code.vscode)            echo "visual-studio-code" ;;
    com.github.copilot)        echo "gh" ;;
    *)
      # Fall back to the last component of the appid in case it matches
      echo "${1##*.}" | tr '[:upper:]' '[:lower:]'
      ;;
  esac
}

case "${BAZAAR_HOOK_STAGE:-}" in

  setup)
    # Only handle install and update; let removal fall through to flatpak.
    case "${BAZAAR_TS_TYPE:-}" in
      install|update) echo "ok" ;;
      *)              echo "pass" ;;
    esac
    ;;

  action)
    PKG="$(appid_to_brew_pkg "${BAZAAR_TS_APPID:-}")"
    # Run brewlove in a sized terminal window; block until complete.
    "$BREWLOVE_GNOME" "$PKG"
    ;;

  teardown)
    # Deny the flatpak transaction — brew already handled the install.
    # "deny" implies "stop" (no further hooks run).
    echo "deny"
    ;;

  *)
    echo "ok"
    ;;

esac
