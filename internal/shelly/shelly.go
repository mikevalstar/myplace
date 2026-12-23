// Package shelly wraps the Shelly CLI (Arch/CachyOS's all-in-one package
// helper) for read-only inventory. Like internal/brew it is present-if-installed:
// callers check Installed first and skip Shelly entirely when it is not on PATH,
// so this package is safe to wire up on every OS (it self-reports unavailable on
// macOS/servers). It never installs, upgrades, syncs, or otherwise mutates
// anything — it only reads the available-updates list. `shelly list-updates all`
// (Shelly 3; 2.x called it `check-updates`) reports native Arch repos, the AUR,
// and Flatpak in a single call. It lists AppImages too, but without both an
// installed and a new version, so they are out of scope here. The adapter
// that turns this into an outdated.Source lives in internal/outdated, so this
// package stays a thin CLI wrapper with no cross-imports (ADR-0010).
package shelly

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"

	"github.com/mikevalstar/myplace/internal/run"
)

type Client struct {
	r run.Runner
}

func New(r run.Runner) *Client {
	return &Client{r: r}
}

// Installed reports whether shelly is on PATH. Cheap and side-effect-free.
func (c *Client) Installed(ctx context.Context) bool {
	_, err := c.r.Run(ctx, "", "shelly", "--version")
	return err == nil
}

// Package is one outdated package. Field names match outdated.Package so the
// adapter in internal/outdated is a trivial conversion.
type Package struct {
	Name    string
	Current string
	Latest  string
}

// shellyDoc is the shape of `shelly list-updates all --json` (captured from
// Shelly 3.4.3 on CachyOS): one array per channel.
type shellyDoc struct {
	Packages []shellyEntry `json:"Packages"` // native Arch repos
	Aur      []shellyEntry `json:"Aur"`
	Flatpak  []shellyEntry `json:"Flatpak"`
}

// shellyEntry covers all three channels. The installed version is
// CurrentVersion for repo packages and Version for AUR and Flatpak.
type shellyEntry struct {
	Name           string `json:"Name"`
	ID             string `json:"Id"` // Flatpak app id; empty for repo/AUR
	CurrentVersion string `json:"CurrentVersion"`
	Version        string `json:"Version"`
	NewVersion     string `json:"NewVersion"` // may be empty for Flatpak
}

// ParseOutdated parses `shelly list-updates all --json`. It skips to the first
// `{` so a status line ahead of the JSON body is harmless.
//
// Packages from a secondary channel (AUR, Flatpak) are prefixed with that channel
// (e.g. `flatpak:GIMP`) so they stay distinguishable once every channel is
// flattened into the single "shelly" source row; native repo packages keep their
// bare name (as pacman shows them). Shelly only lists packages with an update, so
// every named entry is kept, even a Flatpak whose new version it couldn't name.
func ParseOutdated(out []byte) ([]Package, error) {
	trimmed := bytes.TrimSpace(out)
	if len(trimmed) == 0 {
		return nil, nil
	}
	i := bytes.IndexByte(trimmed, '{')
	if i < 0 {
		// Non-empty output with no JSON object at all (e.g. help text): don't
		// silently report "nothing outdated".
		return nil, fmt.Errorf("shelly: no JSON object in output: %q", firstLine(trimmed))
	}

	var doc shellyDoc
	if err := json.Unmarshal(trimmed[i:], &doc); err != nil {
		return nil, err
	}

	var pkgs []Package
	add := func(entries []shellyEntry, prefix string) {
		for _, e := range entries {
			name := cmp.Or(e.Name, e.ID)
			if name == "" {
				continue
			}
			pkgs = append(pkgs, Package{Name: prefix + name, Current: cmp.Or(e.CurrentVersion, e.Version), Latest: e.NewVersion})
		}
	}
	add(doc.Packages, "")
	add(doc.Aur, "aur:")
	add(doc.Flatpak, "flatpak:")
	return pkgs, nil
}

// firstLine returns the first line of b, for use in error messages.
func firstLine(b []byte) string {
	if i := bytes.IndexByte(b, '\n'); i >= 0 {
		return string(b[:i])
	}
	return string(b)
}

// Outdated returns every package with a newer version available across the repo,
// AUR, and Flatpak channels. It reads only — it never runs `shelly sync`/`update`/
// `upgrade`. Shelly exits non-zero when any channel's check fails but still emits
// JSON for the others, so packages can be non-empty alongside an error.
func (c *Client) Outdated(ctx context.Context) ([]Package, error) {
	out, runErr := c.r.Run(ctx, "", "shelly", "list-updates", "all", "--json")
	pkgs, err := ParseOutdated(out)
	return pkgs, cmp.Or(runErr, err)
}
