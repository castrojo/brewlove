package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/castrojo/brewlove/themes"
)

type config struct {
	pkg       string
	theme     string
	dryRun    bool
	noConfirm bool
}

func parseFlags() config {
	var cfg config

	flag.StringVar(&cfg.theme, "theme", "dashboard", "UI theme: dashboard, retro, minimal, log, gnome")
	flag.BoolVar(&cfg.dryRun, "dry-run", false, "show what would be upgraded without doing it")
	flag.BoolVar(&cfg.noConfirm, "yes", false, "skip confirmation screen (used by Bazaar hooks)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: brewlove [flags] [package]\n\n")
		fmt.Fprintf(os.Stderr, "  brewlove               upgrade all outdated packages\n")
		fmt.Fprintf(os.Stderr, "  brewlove <package>     upgrade a single package\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nThemes: ")
		for name := range themes.Available() {
			fmt.Fprintf(os.Stderr, "%s  ", name)
		}
		fmt.Fprintf(os.Stderr, "\n")
	}
	flag.Parse()

	if flag.NArg() > 0 {
		cfg.pkg = flag.Arg(0)
	}
	return cfg
}
