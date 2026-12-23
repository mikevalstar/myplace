package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/mikevalstar/myplace/internal/outdated"
)

func newOutdatedCmd(sources ...outdated.Source) *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "outdated",
		Short: "List outdated packages across package managers (read-only, informational)",
		Long: "Reports packages with a newer version available, grouped by source: mise\n" +
			"always, brew on Macs, shelly on CachyOS, skills (AI agent skills via the\n" +
			"skills.sh CLI) when that CLI is present, and cargo (Rust binaries, via\n" +
			"`cargo install-update`). Informational and read-only:\n" +
			"it never upgrades anything, and it does NOT affect the drift verdict or\n" +
			"`status` exit codes. Each present-if-installed source is skipped when its\n" +
			"CLI isn't resolvable.\n" +
			"Exit codes: 0 all current, 1 updates available, 3 error.",
		Annotations: map[string]string{
			annHeadless:     "myplace outdated --json",
			annExitCodes:    exitCodesOutdated,
			annOutputSchema: "docs/features/outdated-packages.md",
			annInteractive:  "false",
			annNote:         "informational inventory; never mutates and never upgrades. Sources are present-if-installed (brew, shelly, pacman, skills, and cargo are skipped when their CLI isn't on PATH). The cargo source polls crates.io and the pacman source syncs a temporary package database (checkupdates) and asks the AUR (yay), so those two need the network; offline they report a per-source error while the rest still resolve. Distinct from the drift verdict: 1 means 'updates available', not 'out of sync'.",
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			inv := outdated.Collect(cmd.Context(), sources...)
			code := outdated.ExitCode(inv)
			logger.Info("outdated", "sources", len(inv.Sources), "exit", code)
			if jsonOut {
				emitJSON(inv)
			} else {
				fmt.Print(renderOutdatedText(inv))
			}
			os.Exit(code)
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "emit a single JSON document on stdout")
	return cmd
}

func renderOutdatedText(inv outdated.Inventory) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s — outdated packages\n", inv.Machine)
	allCurrent := true
	for _, s := range inv.Sources {
		if !s.Available {
			fmt.Fprintf(&b, "  %s: not available\n", s.Name)
			continue
		}
		if len(s.Packages) == 0 && s.Error == "" {
			fmt.Fprintf(&b, "  %s: up to date\n", s.Name)
			continue
		}
		allCurrent = false
		if len(s.Packages) == 0 {
			fmt.Fprintf(&b, "  %s: could not check\n", s.Name)
		} else {
			fmt.Fprintf(&b, "  %s: %d outdated\n", s.Name, len(s.Packages))
		}
		for _, p := range s.Packages {
			fmt.Fprintf(&b, "    %s %s → %s\n", p.Name, p.Current, p.Latest)
		}
		if s.Error != "" {
			// One line per failed member of a source (errors.Join).
			for line := range strings.Lines(s.Error) {
				fmt.Fprintf(&b, "    ! %s\n", strings.TrimSpace(line))
			}
		}
	}
	if allCurrent {
		fmt.Fprintln(&b, "  all packages current")
	}
	return b.String()
}
