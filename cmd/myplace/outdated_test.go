package main

import (
	"strings"
	"testing"

	"github.com/mikevalstar/myplace/internal/outdated"
)

func TestRenderOutdatedText(t *testing.T) {
	row := []outdated.Package{{Name: "chezmoi", Current: "2.70.5", Latest: "2.75.0"}}
	const allCurrent = "all packages current"
	for name, tc := range map[string]struct {
		src     outdated.SourceResult
		want    []string
		notWant string
	}{
		"partial result shows rows and every error": {
			src:     outdated.SourceResult{Name: "toolchain", Available: true, Packages: row, Error: "mise: HTTP 403\nfnm: HTTP 403"},
			want:    []string{"toolchain: 1 outdated", "chezmoi 2.70.5 → 2.75.0", "    ! mise: HTTP 403\n", "    ! fnm: HTTP 403\n"},
			notWant: allCurrent,
		},
		"a failed check is not all current": {
			src:     outdated.SourceResult{Name: "toolchain", Available: true, Error: "offline"},
			want:    []string{"toolchain: could not check", "! offline"},
			notWant: allCurrent,
		},
		"clean": {
			src:     outdated.SourceResult{Name: "mise", Available: true},
			want:    []string{"mise: up to date", allCurrent},
			notWant: "!",
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := renderOutdatedText(outdated.Inventory{Sources: []outdated.SourceResult{tc.src}})
			for _, w := range tc.want {
				if !strings.Contains(got, w) {
					t.Errorf("missing %q in:\n%s", w, got)
				}
			}
			if strings.Contains(got, tc.notWant) {
				t.Errorf("unexpected %q in:\n%s", tc.notWant, got)
			}
		})
	}
}
