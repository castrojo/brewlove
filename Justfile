# vim: set ft=make :

# Build brewlove
build:
    go build -o brewlove .

# Run brewlove — preview each theme and pick one, then upgrade or dry-run
[group('Apps')]
brewlove:
    #!/usr/bin/env bash
    SELECTED=""
    for THEME in dashboard minimal retro log gnome; do
        go run ./cmd/preview "$THEME"
        gum confirm "Use the $THEME theme?" && SELECTED="$THEME" && break || true
    done
    if [[ -z "$SELECTED" ]]; then
        echo "No theme selected, using dashboard."
        SELECTED="dashboard"
    fi
    gum confirm "Upgrade packages now?" \
        && ./brewlove --theme "$SELECTED" \
        || ./brewlove --theme "$SELECTED" --dry-run

# Static preview of all themes — no TTY needed
preview:
    go run ./cmd/preview

# Run tests
test:
    go test ./...

# Remove built binary
clean:
    rm -f brewlove
