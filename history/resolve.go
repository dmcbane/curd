package history

import (
	"os"
	"path/filepath"
	"strings"
)

// Resolver replays history commands to find the directories they entered.
type Resolver struct {
	// Home is the user's home directory, used for ~, $HOME and bare cd.
	Home string
	// IsDir reports whether a path is an existing directory. It defaults
	// to os.Stat. A cd to a path that is not a directory would have failed
	// in the shell, so it leaves the replayed working directory unchanged.
	IsDir func(string) bool
	// Keyword resolves `curr KEYWORD` lines to the keyword's directory. It
	// may be nil, in which case curr lines only make the working directory
	// unknown.
	Keyword func(string) (string, bool)
}

func osIsDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

var posixCdCommands = map[string]bool{"cd": true, "pushd": true, "chdir": true}

var pwshCdCommands = map[string]bool{
	"cd": true, "chdir": true, "sl": true, "set-location": true,
	"pushd": true, "push-location": true,
}

// target describes where a cd-like command tried to go.
type target struct {
	word    Word
	home    bool // bare cd: go home
	curr    string
	isCurr  bool
	unknown bool // the destination cannot be determined
}

// cdTarget inspects one command segment. ok is false when the segment does
// not change directory at all.
func cdTarget(words []Word, d dialect) (t target, ok bool) {
	for len(words) > 0 && (words[0].Text == "builtin" || words[0].Text == "command") && d == dialectPOSIX {
		words = words[1:]
	}
	if len(words) == 0 {
		return t, false
	}
	name := words[0].Text
	args := words[1:]

	if name == "curr" {
		kw := "default"
		if len(args) > 0 {
			if args[0].Dynamic {
				return target{unknown: true}, true
			}
			kw = args[0].Text
		}
		return target{curr: kw, isCurr: true}, true
	}

	if d == dialectPowerShell {
		if !pwshCdCommands[strings.ToLower(name)] {
			return t, false
		}
		for i := 0; i < len(args); i++ {
			a := args[i]
			lower := strings.ToLower(a.Text)
			if lower == "-path" || lower == "-literalpath" {
				if i+1 < len(args) {
					return target{word: args[i+1]}, true
				}
				return target{unknown: true}, true
			}
			if strings.HasPrefix(a.Text, "-") && !a.Dynamic {
				if a.Text == "-" {
					return target{unknown: true}, true
				}
				continue
			}
			return target{word: a}, true
		}
		// Bare Set-Location behaves differently across PowerShell versions.
		return target{unknown: true}, true
	}

	if !posixCdCommands[name] {
		return t, false
	}
	for i, a := range args {
		if a.Text == "--" && !a.Dynamic {
			if i+1 < len(args) {
				return target{word: args[i+1]}, true
			}
			break
		}
		if a.Text == "-" || strings.HasPrefix(a.Text, "+") {
			// cd - and pushd +N depend on the directory stack.
			return target{unknown: true}, true
		}
		if strings.HasPrefix(a.Text, "-") && !a.Dynamic {
			continue // -P, -L, -e, -@
		}
		return target{word: a}, true
	}
	if name == "pushd" {
		return target{unknown: true}, true // bare pushd swaps the stack
	}
	return target{home: true}, true
}

// Visits replays cmds and returns the directories they entered, in order.
func (r Resolver) Visits(cmds []Command, f Format) []Visit {
	isDir := r.IsDir
	if isDir == nil {
		isDir = osIsDir
	}
	d := dialectPOSIX
	if f == FormatPowerShell {
		d = dialectPowerShell
	}

	var visits []Visit
	cwd := "" // replayed working directory; "" means unknown
	for _, cmd := range cmds {
		for _, words := range splitWords(cmd.Text, d) {
			t, ok := cdTarget(words, d)
			if !ok {
				continue
			}
			dir, weight := r.destination(t, cwd)
			if dir == "" {
				cwd = ""
				continue
			}
			if !isDir(dir) {
				continue // the cd failed; the shell stayed where it was
			}
			cwd = dir
			visits = append(visits, Visit{Dir: dir, When: cmd.When, Weight: weight})
		}
	}
	return visits
}

// destination resolves a target against cwd. It returns "" when the
// destination cannot be known.
func (r Resolver) destination(t target, cwd string) (string, float64) {
	switch {
	case t.unknown:
		return "", 0
	case t.home:
		if r.Home == "" {
			return "", 0
		}
		return filepath.Clean(r.Home), 1
	case t.isCurr:
		if r.Keyword == nil {
			return "", 0
		}
		p, ok := r.Keyword(t.curr)
		if !ok || !filepath.IsAbs(p) {
			return "", 0
		}
		return filepath.Clean(p), 1
	}

	w := t.word
	if w.Dynamic {
		return "", 0
	}
	path := w.Text
	switch {
	case w.Home:
		if r.Home == "" {
			return "", 0
		}
		path = r.Home + path
	case w.Tilde:
		if path != "~" && !strings.HasPrefix(path, "~/") && !strings.HasPrefix(path, `~\`) {
			return "", 0 // ~user: another user's home
		}
		if r.Home == "" {
			return "", 0
		}
		path = r.Home + path[1:]
	}
	if filepath.IsAbs(path) {
		return filepath.Clean(path), 1
	}
	if cwd == "" {
		return "", 0
	}
	return filepath.Join(cwd, path), RelativeWeight
}
