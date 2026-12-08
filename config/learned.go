package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// DefaultTop is the number of learned directories kept when the learned file
// does not say otherwise.
const DefaultTop = 10

// DefaultMaxAge is how old learned entries may get before a lazy refresh.
const DefaultMaxAge = "24h"

// DefaultExclude lists directory prefixes that are never learned.
var DefaultExclude = []string{"/tmp", "/proc", "/sys", "/dev", "/run", "/var/tmp"}

// LearnSettings configures how directories are learned from shell history.
type LearnSettings struct {
	// Top is the number of learned entries to keep.
	Top int `yaml:"top"`
	// MaxAge is a Go duration ("24h"); learned entries older than this are
	// refreshed lazily by ls and keyword lookups.
	MaxAge string `yaml:"max_age"`
	// Sources lists history files to read. "auto" means discover the visits
	// log and the usual shell history files.
	Sources []string `yaml:"sources"`
	// Exclude lists directory prefixes that are never learned.
	Exclude []string `yaml:"exclude"`
}

// DirStat is the decayed visit score of a directory folded in from the
// visits log, valid as of AsOf.
type DirStat struct {
	Score float64   `yaml:"score"`
	AsOf  time.Time `yaml:"as_of"`
}

// Learned holds directories learned from shell history. It lives beside the
// main configuration file (see LearnedFilename) so that the saved bookmarks
// in .curdrc are never rewritten by a refresh.
type Learned struct {
	File        string             `yaml:"-"`
	Settings    LearnSettings      `yaml:"settings"`
	RefreshedAt time.Time          `yaml:"refreshed_at"`
	Entries     map[string]string  `yaml:"entries"`
	Ignored     []string           `yaml:"ignored"`
	Visits      map[string]DirStat `yaml:"visits"`
}

// LearnedFilename returns the learned-entries file paired with configFile.
func LearnedFilename(configFile string) string {
	return configFile + ".learned"
}

// NewLearned returns an empty Learned with default settings, bound to file.
func NewLearned(file string) *Learned {
	l := &Learned{File: file}
	if err := l.applyDefaults(); err != nil {
		// Defaults are constants; failing here is a programming error.
		panic(err)
	}
	return l
}

// ReadLearned loads a learned file. It returns (nil, nil) when the file does
// not exist, meaning learning has never been enabled. A file that exists but
// cannot be parsed is an error; it is never reset, so the ignore list and
// visit history survive.
func ReadLearned(file string) (*Learned, error) {
	content, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	l := &Learned{}
	if err := yaml.Unmarshal(content, l); err != nil {
		return nil, fmt.Errorf("parse %s: %w", file, err)
	}
	l.File = file
	if err := l.applyDefaults(); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return l, nil
}

func (l *Learned) applyDefaults() error {
	if l.Settings.Top < 0 {
		return fmt.Errorf("settings.top must not be negative, got %d", l.Settings.Top)
	}
	if l.Settings.Top == 0 {
		l.Settings.Top = DefaultTop
	}
	if l.Settings.MaxAge == "" {
		l.Settings.MaxAge = DefaultMaxAge
	}
	if _, err := time.ParseDuration(l.Settings.MaxAge); err != nil {
		return fmt.Errorf("settings.max_age %q: %w", l.Settings.MaxAge, err)
	}
	if len(l.Settings.Sources) == 0 {
		l.Settings.Sources = []string{"auto"}
	}
	// A nil Exclude means "not set"; an explicit empty list disables excludes.
	if l.Settings.Exclude == nil {
		l.Settings.Exclude = append([]string(nil), DefaultExclude...)
	}
	if l.Entries == nil {
		l.Entries = make(map[string]string)
	}
	if l.Visits == nil {
		l.Visits = make(map[string]DirStat)
	}
	return nil
}

// MaxAge returns the parsed refresh interval. Settings are validated when the
// file is read, so this cannot fail for a Learned from ReadLearned or
// NewLearned.
func (l *Learned) MaxAge() time.Duration {
	d, err := time.ParseDuration(l.Settings.MaxAge)
	if err != nil {
		panic(fmt.Sprintf("unvalidated max_age %q: %v", l.Settings.MaxAge, err))
	}
	return d
}

// IsIgnored reports whether path is on the ignore list.
func (l *Learned) IsIgnored(path string) bool {
	for _, p := range l.Ignored {
		if p == path {
			return true
		}
	}
	return false
}

// Write saves the learned file with 0600 permissions. It writes a
// temporary file in the same directory and renames it into place, so a
// concurrent refresh from another terminal or an interrupted write can never
// leave a half-written file, which would make every curd command fail.
func (l *Learned) Write() (err error) {
	content, err := yaml.Marshal(l)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(l.File), filepath.Base(l.File)+".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			if rmErr := os.Remove(tmp.Name()); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
				err = fmt.Errorf("%w (and removing temporary file %s: %v)", err, tmp.Name(), rmErr)
			}
		}
	}()
	if _, err = tmp.Write(content); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), l.File)
}
