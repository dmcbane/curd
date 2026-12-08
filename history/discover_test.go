package history

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestVisitsLogPath(t *testing.T) {
	cases := []struct {
		env  Env
		want string
	}{
		{Env{Home: "/h", CurdVisits: "/custom/v"}, "/custom/v"},
		{Env{Home: "/h", XDGStateHome: "/state"}, "/state/curd/visits"},
		{Env{Home: "/h"}, "/h/.local/state/curd/visits"},
		{Env{Home: `C:\Users\u`, GOOS: "windows", LocalAppData: `C:\Users\u\AppData\Local`}, filepath.Join(`C:\Users\u\AppData\Local`, "curd", "visits")},
	}
	for _, tc := range cases {
		if got := VisitsLogPath(tc.env); got != tc.want {
			t.Errorf("VisitsLogPath(%+v) = %q, want %q", tc.env, got, tc.want)
		}
	}
}

func TestDiscover(t *testing.T) {
	home := t.TempDir()
	touch(t, filepath.Join(home, ".bash_history"))
	touch(t, filepath.Join(home, ".zsh_history"))
	touch(t, filepath.Join(home, ".local/share/fish/fish_history"))
	touch(t, filepath.Join(home, ".local/state/curd/visits"))
	// HISTFILE pointing at an already-listed file must not duplicate it.
	env := Env{Home: home, HistFile: filepath.Join(home, ".zsh_history")}

	got, err := Discover(env)
	if err != nil {
		t.Fatal(err)
	}
	want := []Source{
		{Path: filepath.Join(home, ".local/state/curd/visits"), Format: FormatVisits},
		{Path: filepath.Join(home, ".zsh_history"), Format: FormatZsh},
		{Path: filepath.Join(home, ".bash_history"), Format: FormatBash},
		{Path: filepath.Join(home, ".local/share/fish/fish_history"), Format: FormatFish},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %#v\nwant %#v", got, want)
	}
}

func TestDiscover_NothingFound(t *testing.T) {
	got, err := Discover(Env{Home: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("expected no sources, got %v", got)
	}
}

func TestCandidates_ListsSearchedLocations(t *testing.T) {
	c := Candidates(Env{Home: "/h", XDGDataHome: "/data", ZDotDir: "/zd"})
	want := map[string]bool{
		"/h/.local/state/curd/visits": true,
		"/zd/.zsh_history":            true,
		"/h/.zsh_history":             true,
		"/h/.histfile":                true,
		"/h/.bash_history":            true,
		"/data/fish/fish_history":     true,
		"/data/powershell/PSReadLine/ConsoleHost_history.txt": true,
	}
	got := map[string]bool{}
	for _, s := range c {
		got[s.Path] = true
	}
	for p := range want {
		if !got[p] {
			t.Errorf("missing candidate %s (got %v)", p, c)
		}
	}
}
