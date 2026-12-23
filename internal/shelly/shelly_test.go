package shelly

import (
	"context"
	"errors"
	"slices"
	"testing"
)

// Trimmed from real `shelly list-updates all --json` output (Shelly 3.4.3 on
// CachyOS). That box had no Flatpak backend, so the Flatpak entries follow
// Shelly's own JSON writer (list_updates.zig) instead.
const realOutput = `{"Packages":[{"Name":"appstream","OldName":"appstream","CurrentVersion":"1.2.3-1.1","NewVersion":"1.2.4-1.1","DownloadSize":2634598,"Repository":"cachyos-extra-v3","Depends":["cairo"],"OptDepends":[]},{"Name":"mesa","OldName":"mesa","CurrentVersion":"3:26.3.2-2","NewVersion":"3:26.3.3-1"}],"Aur":[{"Name":"google-chrome","Version":"150.0.7871.186-1","NewVersion":"159.0.8154.112-1","DownloadSize":0,"PackageBase":"google-chrome"}],"AppImage":[{"Name":"Editor","Version":"2","DownloadUrl":"https://example.org/app.AppImage","IsUpdateAvailable":true}],"Flatpak":[{"Id":"com.axosoft.GitKraken","Name":"GitKraken","Version":"12.7.0","NewVersion":"12.8.0"},{"Id":"org.freedesktop.Sdk","Name":"","Version":"25.08.20","NewVersion":""}]}
`

func TestParseOutdated(t *testing.T) {
	pkgs, err := ParseOutdated([]byte(realOutput))
	if err != nil {
		t.Fatal(err)
	}
	want := []Package{
		{Name: "appstream", Current: "1.2.3-1.1", Latest: "1.2.4-1.1"},
		{Name: "mesa", Current: "3:26.3.2-2", Latest: "3:26.3.3-1"},
		{Name: "aur:google-chrome", Current: "150.0.7871.186-1", Latest: "159.0.8154.112-1"},
		{Name: "flatpak:GitKraken", Current: "12.7.0", Latest: "12.8.0"},
		// No name falls back to the id; an unknown new version keeps the row.
		{Name: "flatpak:org.freedesktop.Sdk", Current: "25.08.20"},
	}
	if !slices.Equal(pkgs, want) {
		t.Errorf("got  %+v\nwant %+v", pkgs, want)
	}
}

func TestParseOutdatedEmpty(t *testing.T) {
	// Nothing outdated: empty channel arrays (with or without the preamble line)
	// and truly empty output all yield zero packages without erroring.
	for _, in := range []string{
		"Checking for updates...\n{\"Packages\":[],\"Aur\":[],\"AppImage\":[],\"Flatpak\":[]}",
		`{"Packages":[],"Aur":[],"Flatpak":[]}`,
		``,
		"   \n",
	} {
		pkgs, err := ParseOutdated([]byte(in))
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		if len(pkgs) != 0 {
			t.Fatalf("%q: want 0 packages, got %d", in, len(pkgs))
		}
	}
}

func TestParseOutdatedNoJSON(t *testing.T) {
	// Non-empty output with no JSON object must error rather than silently report
	// "nothing outdated". Shelly 3 prints its help, exit 0, for a removed command.
	if _, err := ParseOutdated([]byte("\nDescription:\n  Shelly — a native, unified package manager")); err == nil {
		t.Error("expected an error when output carries no JSON object")
	}
}

func TestParseOutdatedMalformed(t *testing.T) {
	if _, err := ParseOutdated([]byte("Checking...\n{ this is not json")); err == nil {
		t.Error("expected an error for malformed JSON")
	}
}

type fakeRunner struct {
	out string
	err error
}

func (f fakeRunner) Run(context.Context, string, string, ...string) ([]byte, error) {
	return []byte(f.out), f.err
}

func TestOutdatedPartialFailure(t *testing.T) {
	// Shelly exits 1 when one channel's check fails but still prints the others:
	// keep those rows and report the failure too.
	failed := errors.New("Could not check for aur updates")
	pkgs, err := New(fakeRunner{realOutput, failed}).Outdated(context.Background())
	if len(pkgs) != 5 || !errors.Is(err, failed) {
		t.Errorf("want 5 packages and the failure, got %d packages, err %v", len(pkgs), err)
	}
}
