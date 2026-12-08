// Package history reads shell history files and curd's own visits log and
// turns them into directory visits that can be ranked.
//
// Shell history records commands, not working directories, so commands are
// replayed by a Resolver: absolute targets are taken as is, and relative
// targets are resolved against the replayed working directory at reduced
// weight. The visits log written by the `curd hook` shell snippets records
// $PWD directly and needs no resolution.
package history

import (
	"path/filepath"
	"strings"
	"time"
)

// Command is one entry of a shell history file.
type Command struct {
	Text string
	// When is the time the command ran, or the zero time when the history
	// format does not record it.
	When time.Time
}

// Visit is one arrival in a directory.
type Visit struct {
	// Dir is an absolute, cleaned path.
	Dir string
	// When is the time of the visit, or the zero time when unknown.
	When time.Time
	// Weight is 1 for certain visits and RelativeWeight for visits whose
	// directory was reconstructed by replaying relative cd commands.
	Weight float64
}

// RelativeWeight is the weight of a visit reconstructed from a relative cd.
// Interleaved sessions in one history file can make the replay wrong, so
// such visits count for less.
const RelativeWeight = 0.5

// Format identifies a history file format.
type Format int

const (
	FormatBash Format = iota
	FormatZsh
	FormatFish
	FormatPowerShell
	FormatVisits
)

var formatNames = map[Format]string{
	FormatBash:       "bash",
	FormatZsh:        "zsh",
	FormatFish:       "fish",
	FormatPowerShell: "pwsh",
	FormatVisits:     "visits",
}

func (f Format) String() string {
	if name, ok := formatNames[f]; ok {
		return name
	}
	return "unknown"
}

// FormatForPath splits a source spec into its path and format. A spec may
// name its format explicitly with a prefix such as "zsh:/path/to/file";
// otherwise the format is guessed from the file name, defaulting to bash
// (plain one-command-per-line).
func FormatForPath(spec string) (string, Format) {
	for format, name := range formatNames {
		if prefix := name + ":"; strings.HasPrefix(spec, prefix) {
			return strings.TrimPrefix(spec, prefix), format
		}
	}
	base := filepath.Base(strings.ReplaceAll(spec, `\`, "/"))
	switch {
	case base == "visits":
		return spec, FormatVisits
	case base == "fish_history":
		return spec, FormatFish
	case strings.HasPrefix(base, "ConsoleHost_history"):
		return spec, FormatPowerShell
	case strings.Contains(base, "zsh") || base == ".histfile":
		return spec, FormatZsh
	}
	return spec, FormatBash
}
