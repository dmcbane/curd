// Package learn ranks the directories a user visits most and keeps the top
// N as learned curd entries.
package learn

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/dmcbane/curd/v3/config"
	"github.com/dmcbane/curd/v3/history"
)

// HalfLife is how long it takes a visit to lose half its weight. Exponential
// decay composes, so a stored score can be aged forward by multiplying by
// decay(elapsed); that is what lets the visits log be folded into totals
// and deleted.
const HalfLife = 7 * 24 * time.Hour

// UntimedSpan is the age assigned to the oldest command of a history file
// without timestamps; later commands are spread evenly up to now.
const UntimedSpan = 30 * 24 * time.Hour

// minScore is the score below which stored visit totals are dropped.
const minScore = 0.01

func decay(age time.Duration) float64 {
	if age <= 0 {
		return 1
	}
	return math.Pow(0.5, float64(age)/float64(HalfLife))
}

// Options controls one Learn run.
type Options struct {
	// Top overrides and saves settings.top when positive.
	Top int
	// Sources lists history files to read. nil means use settings.sources.
	Sources []history.Source
	// Env locates history files and the visits log.
	Env history.Env
	// Now is the time scores are computed at.
	Now time.Time
	// DryRun ranks without consuming the visits log or writing anything.
	DryRun bool
	// IsDir reports whether a path is an existing directory (default os.Stat).
	IsDir func(string) bool
}

// SourceReport describes how one history file was used.
type SourceReport struct {
	Source   history.Source
	Visits   int
	BadLines []int
	Err      error
}

// Ranked is one learned directory.
type Ranked struct {
	Keyword string
	Dir     string
	Score   float64
}

// Report is what a Learn run did.
type Report struct {
	Sources []SourceReport
	// Ranked lists the learned entries, best first.
	Ranked []Ranked
	// LearnedFile is where the entries were (or, in a dry run, would be)
	// written.
	LearnedFile string
}

func osIsDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

// cloneLearned deep-copies l so a dry run can work without side effects.
func cloneLearned(l *config.Learned) *config.Learned {
	c := *l
	c.Settings.Sources = append([]string(nil), l.Settings.Sources...)
	c.Settings.Exclude = append([]string(nil), l.Settings.Exclude...)
	c.Ignored = append([]string(nil), l.Ignored...)
	c.Entries = make(map[string]string, len(l.Entries))
	for k, v := range l.Entries {
		c.Entries[k] = v
	}
	c.Visits = make(map[string]config.DirStat, len(l.Visits))
	for k, v := range l.Visits {
		c.Visits[k] = v
	}
	return &c
}

// Learn reads history, ranks directories, and replaces c.Learned's entries
// with the top N. Unless opts.DryRun is set it writes the learned file and
// consumes the visits log.
func Learn(c *config.Config, opts Options) (*Report, error) {
	isDir := opts.IsDir
	if isDir == nil {
		isDir = osIsDir
	}
	if opts.Now.IsZero() {
		opts.Now = time.Now()
	}

	var l *config.Learned
	if c.Learned != nil {
		l = cloneLearned(c.Learned)
	} else {
		l = config.NewLearned(config.LearnedFilename(c.ConfigFile))
	}
	if opts.Top > 0 {
		l.Settings.Top = opts.Top
	}
	report := &Report{LearnedFile: l.File}

	sources, err := resolveSources(l, opts)
	if err != nil {
		return nil, err
	}

	resolver := history.Resolver{
		Home:  opts.Env.Home,
		IsDir: isDir,
		Keyword: func(kw string) (string, bool) {
			p, _, ok := c.Lookup(kw)
			return p, ok
		},
	}

	scores := map[string]float64{}
	var consumed []string
	succeeded := 0
	for _, src := range sources {
		sr := SourceReport{Source: src}
		var visits []history.Visit
		if src.Format == history.FormatVisits {
			var files []string
			visits, sr.BadLines, files, sr.Err = readVisitsLog(src.Path, opts.DryRun)
			consumed = append(consumed, files...)
			if sr.Err == nil {
				foldVisits(l, visits, opts.Now)
			}
		} else {
			visits, sr.Err = readHistory(src, resolver, opts.Now)
			if sr.Err == nil {
				for _, v := range visits {
					scores[v.Dir] += v.Weight * decay(opts.Now.Sub(v.When))
				}
			}
		}
		sr.Visits = len(visits)
		if sr.Err == nil {
			succeeded++
		}
		report.Sources = append(report.Sources, sr)
	}
	if len(sources) > 0 && succeeded == 0 {
		var msgs []string
		for _, sr := range report.Sources {
			msgs = append(msgs, sr.Err.Error())
		}
		return nil, fmt.Errorf("no history could be read:\n  %s", strings.Join(msgs, "\n  "))
	}

	// Stored visit totals, aged to now.
	for dir, st := range l.Visits {
		aged := st.Score * decay(opts.Now.Sub(st.AsOf))
		if aged < minScore {
			delete(l.Visits, dir)
			continue
		}
		l.Visits[dir] = config.DirStat{Score: aged, AsOf: opts.Now}
		scores[dir] += aged
	}

	if len(scores) == 0 && len(sources) == 0 {
		return nil, noHistoryError(opts.Env)
	}

	ranked := rank(scores, eligible(c, l, opts.Env.Home, isDir), l.Settings.Top)
	var dirs []string
	for _, r := range ranked {
		dirs = append(dirs, r.Dir)
	}
	taken := map[string]bool{}
	for kw := range c.Paths {
		taken[kw] = true
	}
	l.Entries = assignKeywords(dirs, l.Entries, taken)
	kwByDir := map[string]string{}
	for kw, dir := range l.Entries {
		kwByDir[dir] = kw
	}
	for i := range ranked {
		ranked[i].Keyword = kwByDir[ranked[i].Dir]
	}
	report.Ranked = ranked
	l.RefreshedAt = opts.Now

	if opts.DryRun {
		return report, nil
	}
	if err := l.Write(); err != nil {
		return nil, fmt.Errorf("write %s: %w", l.File, err)
	}
	c.Learned = l
	// Only now that their visits are safely folded into the learned file
	// may the consumed logs go.
	for _, f := range consumed {
		// A concurrent refresh may have taken this file as a leftover and
		// removed it already; its visits are then saved by that run.
		if err := os.Remove(f); err != nil && !errors.Is(err, os.ErrNotExist) {
			return report, fmt.Errorf("remove consumed visits log: %w", err)
		}
	}
	return report, nil
}

func noHistoryError(env history.Env) error {
	var paths []string
	for _, s := range history.Candidates(env) {
		paths = append(paths, s.Path)
	}
	return fmt.Errorf("no shell history found; looked in:\n  %s\nenable tracking with `curd hook` or pass --history FILE", strings.Join(paths, "\n  "))
}

// resolveSources turns settings.sources (or opts.Sources) into files.
func resolveSources(l *config.Learned, opts Options) ([]history.Source, error) {
	if opts.Sources != nil {
		return opts.Sources, nil
	}
	var out []history.Source
	seen := map[string]bool{}
	add := func(s history.Source) {
		if !seen[s.Path] {
			seen[s.Path] = true
			out = append(out, s)
		}
	}
	for _, spec := range l.Settings.Sources {
		if spec == "auto" {
			found, err := history.Discover(opts.Env)
			if err != nil {
				return nil, err
			}
			for _, s := range found {
				add(s)
			}
			// The visits log counts even when only an interrupted run's
			// leftover exists.
			logPath := history.VisitsLogPath(opts.Env)
			if left, _ := filepath.Glob(logPath + ".consuming*"); len(left) > 0 {
				add(history.Source{Path: logPath, Format: history.FormatVisits})
			}
			continue
		}
		path, format := history.FormatForPath(spec)
		if strings.HasPrefix(path, "~/") {
			path = filepath.Join(opts.Env.Home, path[2:])
		}
		add(history.Source{Path: path, Format: format})
	}
	if len(out) == 0 && len(opts.Sources) == 0 && len(l.Visits) == 0 {
		return nil, noHistoryError(opts.Env)
	}
	return out, nil
}

// readHistory parses one shell history file into visits, giving commands
// without timestamps evenly spread pseudo-times so later lines count more.
func readHistory(src history.Source, r history.Resolver, now time.Time) ([]history.Visit, error) {
	f, err := os.Open(src.Path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cmds, err := history.ParseCommands(f, src.Format)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", src.Path, err)
	}
	n := len(cmds)
	for i := range cmds {
		if cmds[i].When.IsZero() {
			age := time.Duration(float64(UntimedSpan) * float64(n-1-i) / float64(n))
			cmds[i].When = now.Add(-age)
		}
	}
	return r.Visits(cmds, src.Format), nil
}

// readVisitsLog reads the visits log and any leftovers of interrupted runs.
// Unless dryRun is set, the live log is first renamed aside so shells start
// a fresh one; the returned files are to be deleted once their visits are
// saved.
func readVisitsLog(path string, dryRun bool) (visits []history.Visit, bad []int, files []string, err error) {
	leftovers, err := filepath.Glob(path + ".consuming*")
	if err != nil {
		return nil, nil, nil, err
	}
	files = leftovers
	if dryRun {
		files = append(files, path)
	} else {
		aside := fmt.Sprintf("%s.consuming-%d", path, os.Getpid())
		err := os.Rename(path, aside)
		switch {
		case err == nil:
			files = append(files, aside)
		case errors.Is(err, os.ErrNotExist) && len(leftovers) > 0:
			// Only leftovers to read.
		default:
			return nil, nil, nil, err
		}
	}
	for _, name := range files {
		f, err := os.Open(name)
		if errors.Is(err, os.ErrNotExist) && dryRun && name == path {
			continue
		}
		if err != nil {
			return nil, nil, nil, err
		}
		v, b, err := history.ParseVisitsLog(f)
		f.Close()
		if err != nil {
			return nil, nil, nil, fmt.Errorf("read %s: %w", name, err)
		}
		visits = append(visits, v...)
		bad = append(bad, b...)
	}
	if dryRun {
		files = nil
	}
	return visits, bad, files, nil
}

// foldVisits adds visits to l's stored per-directory totals, as of now.
func foldVisits(l *config.Learned, visits []history.Visit, now time.Time) {
	for _, v := range visits {
		st := l.Visits[v.Dir]
		score := st.Score*decay(now.Sub(st.AsOf)) + v.Weight*decay(now.Sub(v.When))
		if st.AsOf.IsZero() {
			score = v.Weight * decay(now.Sub(v.When))
		}
		l.Visits[v.Dir] = config.DirStat{Score: score, AsOf: now}
	}
}

// eligible returns the filter deciding which directories may be learned.
func eligible(c *config.Config, l *config.Learned, home string, isDir func(string) bool) func(string) bool {
	saved := map[string]bool{}
	for _, p := range c.Paths {
		saved[filepath.Clean(p)] = true
	}
	cleanHome := ""
	if home != "" {
		cleanHome = filepath.Clean(home)
	}
	return func(dir string) bool {
		if !filepath.IsAbs(dir) || filepath.Dir(dir) == dir || dir == cleanHome {
			return false
		}
		if saved[dir] || l.IsIgnored(dir) {
			return false
		}
		for _, ex := range l.Settings.Exclude {
			ex = filepath.Clean(ex)
			if dir == ex || strings.HasPrefix(dir, ex+string(filepath.Separator)) {
				return false
			}
		}
		return isDir(dir)
	}
}

// rank returns the top n eligible directories by score, ties broken by
// path so results are stable.
func rank(scores map[string]float64, ok func(string) bool, n int) []Ranked {
	var all []Ranked
	for dir, s := range scores {
		if ok(dir) {
			all = append(all, Ranked{Dir: dir, Score: s})
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Score != all[j].Score {
			return all[i].Score > all[j].Score
		}
		return all[i].Dir < all[j].Dir
	})
	if len(all) > n {
		all = all[:n]
	}
	return all
}
