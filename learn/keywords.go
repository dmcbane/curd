package learn

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Reserved are words curd parses as commands, so they can never be learned
// keywords.
var Reserved = map[string]bool{
	"clean": true, "ls": true, "list": true, "rm": true, "remove": true,
	"save": true, "learn": true, "pin": true, "hook": true, "default": true,
	"help": true, "version": true, "completion": true, "comp": true,
	"completions": true, "get": true, "init": true,
}

// sanitize turns a directory name into a keyword: lowercase ASCII letters,
// digits, '-', '_' and '.', with runs of anything else replaced by a single
// '-', and no leading or trailing '-' or '.' (a leading '-' would read as an
// option).
func sanitize(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		ok := r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' || r == '.' || r == '-'
		if !ok || r == '-' {
			if !dash {
				b.WriteByte('-')
			}
			dash = true
			continue
		}
		b.WriteRune(r)
		dash = false
	}
	kw := strings.Trim(b.String(), "-.")
	if kw == "" {
		return "dir"
	}
	return kw
}

// candidates yields keyword names for dir in order of preference: its base
// name, then parent-base, then base-2, base-3, ...
func candidates(dir string) func() string {
	base := sanitize(filepath.Base(dir))
	var withParent string
	if parent := filepath.Dir(dir); parent != dir && filepath.Dir(parent) != parent {
		withParent = sanitize(filepath.Base(parent)) + "-" + base
	}
	step := 0
	return func() string {
		step++
		switch {
		case step == 1:
			return base
		case step == 2 && withParent != "":
			return withParent
		case step == 2:
			step++
		}
		return fmt.Sprintf("%s-%d", base, step-1)
	}
}

// assignKeywords names the ranked directories. A directory keeps the
// keyword it had last time (previous maps keyword to path) unless that
// keyword is reserved or taken by a saved bookmark; others get a fresh name
// that collides with nothing in taken, Reserved, or this round.
func assignKeywords(dirs []string, previous map[string]string, taken map[string]bool) map[string]string {
	used := map[string]bool{}
	free := func(kw string) bool { return !used[kw] && !taken[kw] && !Reserved[kw] }

	prevByDir := map[string]string{}
	for kw, dir := range previous {
		prevByDir[dir] = kw
	}

	out := map[string]string{}
	named := map[string]bool{}
	for _, dir := range dirs {
		if kw, ok := prevByDir[dir]; ok && free(kw) {
			out[kw] = dir
			used[kw] = true
			named[dir] = true
		}
	}
	for _, dir := range dirs {
		if named[dir] {
			continue
		}
		next := candidates(dir)
		kw := next()
		for !free(kw) {
			kw = next()
		}
		out[kw] = dir
		used[kw] = true
	}
	return out
}
