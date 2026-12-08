package history

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Env holds the environment that decides where history files live. Tests
// build one directly; EnvFromOS reads the real environment.
type Env struct {
	Home         string
	HistFile     string // $HISTFILE, when exported
	ZDotDir      string // $ZDOTDIR
	XDGDataHome  string // $XDG_DATA_HOME
	XDGStateHome string // $XDG_STATE_HOME
	CurdVisits   string // $CURD_VISITS
	AppData      string // %APPDATA% (Windows)
	LocalAppData string // %LOCALAPPDATA% (Windows)
	GOOS         string
}

// EnvFromOS reads Env from the process environment.
func EnvFromOS() Env {
	home := os.Getenv("HOME")
	if runtime.GOOS == "windows" {
		home = os.Getenv("USERPROFILE")
	}
	return Env{
		Home:         home,
		HistFile:     os.Getenv("HISTFILE"),
		ZDotDir:      os.Getenv("ZDOTDIR"),
		XDGDataHome:  os.Getenv("XDG_DATA_HOME"),
		XDGStateHome: os.Getenv("XDG_STATE_HOME"),
		CurdVisits:   os.Getenv("CURD_VISITS"),
		AppData:      os.Getenv("APPDATA"),
		LocalAppData: os.Getenv("LOCALAPPDATA"),
		GOOS:         runtime.GOOS,
	}
}

// Source is one history file and its format.
type Source struct {
	Path   string
	Format Format
}

// VisitsLogPath returns where the `curd hook` snippets append visits. The
// shell snippets compute the same default; keep the two in sync.
func VisitsLogPath(env Env) string {
	if env.CurdVisits != "" {
		return env.CurdVisits
	}
	if env.GOOS == "windows" && env.LocalAppData != "" {
		return filepath.Join(env.LocalAppData, "curd", "visits")
	}
	if env.XDGStateHome != "" {
		return filepath.Join(env.XDGStateHome, "curd", "visits")
	}
	return filepath.Join(env.Home, ".local", "state", "curd", "visits")
}

// Candidates lists every location auto-discovery checks, in priority
// order, whether or not the files exist.
func Candidates(env Env) []Source {
	var c []Source
	add := func(path string, f Format) {
		if path != "" {
			c = append(c, Source{Path: path, Format: f})
		}
	}
	add(VisitsLogPath(env), FormatVisits)
	if env.HistFile != "" {
		path, f := FormatForPath(env.HistFile)
		add(path, f)
	}
	if env.ZDotDir != "" {
		add(filepath.Join(env.ZDotDir, ".zsh_history"), FormatZsh)
	}
	add(filepath.Join(env.Home, ".zsh_history"), FormatZsh)
	add(filepath.Join(env.Home, ".histfile"), FormatZsh)
	add(filepath.Join(env.Home, ".bash_history"), FormatBash)

	dataHome := env.XDGDataHome
	if dataHome == "" {
		dataHome = filepath.Join(env.Home, ".local", "share")
	}
	add(filepath.Join(dataHome, "fish", "fish_history"), FormatFish)
	if env.GOOS == "windows" && env.AppData != "" {
		add(filepath.Join(env.AppData, "Microsoft", "Windows", "PowerShell", "PSReadLine", "ConsoleHost_history.txt"), FormatPowerShell)
	} else {
		add(filepath.Join(dataHome, "powershell", "PSReadLine", "ConsoleHost_history.txt"), FormatPowerShell)
	}
	return c
}

// Discover returns the candidate history files that exist, without
// duplicates. A candidate that exists but cannot be inspected is an error.
func Discover(env Env) ([]Source, error) {
	var found []Source
	seen := map[string]bool{}
	for _, s := range Candidates(env) {
		clean := filepath.Clean(s.Path)
		if seen[clean] {
			continue
		}
		seen[clean] = true
		info, err := os.Stat(clean)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("check history file %s: %w", clean, err)
		}
		if info.IsDir() {
			continue
		}
		found = append(found, Source{Path: clean, Format: s.Format})
	}
	return found, nil
}
