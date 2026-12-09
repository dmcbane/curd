package execute

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dmcbane/curd/v3/args"
	"github.com/dmcbane/curd/v3/config"
	"github.com/dmcbane/curd/v3/history"
	"github.com/dmcbane/curd/v3/learn"
)

// lazyRefresh re-learns when the learned entries are older than max_age.
// It runs on the path `curr` takes, whose stdout becomes a cd target, so
// everything it reports goes to stderr; a failed refresh keeps the old
// entries and says so rather than failing the lookup.
func lazyRefresh(c *config.Config) {
	if c.Learned == nil {
		return // learning never enabled
	}
	now := time.Now()
	if now.Sub(c.Learned.RefreshedAt) < c.Learned.MaxAge() {
		return
	}
	rep, err := learn.Learn(c, learn.Options{Env: history.EnvFromOS(), Now: now})
	if err != nil {
		fmt.Fprintf(os.Stderr, "curd: refreshing learned directories failed, keeping the previous ones: %v\n", err)
		return
	}
	reportSources(rep, false)
}

// reportSources prints per-source problems to stderr, and with verbose,
// what each source contributed (also to stderr).
func reportSources(rep *learn.Report, verbose bool) {
	for _, sr := range rep.Sources {
		switch {
		case sr.Err != nil:
			fmt.Fprintf(os.Stderr, "curd: skipped %s: %v\n", sr.Source.Path, sr.Err)
		case len(sr.BadLines) > 0:
			fmt.Fprintf(os.Stderr, "curd: %s: ignored %d malformed line(s), first at line %d\n", sr.Source.Path, len(sr.BadLines), sr.BadLines[0])
		}
		if verbose && sr.Err == nil {
			fmt.Fprintf(os.Stderr, "curd: read %s (%s): %d directory visits\n", sr.Source.Path, sr.Source.Format, sr.Visits)
		}
	}
}

func runLearn(a args.Args, c *config.Config) error {
	env := history.EnvFromOS()
	opts := learn.Options{Top: a.Top, Env: env, Now: time.Now(), DryRun: a.DryRun}
	if len(a.HistoryFiles) > 0 {
		opts.Sources = []history.Source{}
		for _, spec := range a.HistoryFiles {
			path, format := history.FormatForPath(spec)
			if strings.HasPrefix(path, "~/") {
				path = filepath.Join(env.Home, path[2:])
			}
			opts.Sources = append(opts.Sources, history.Source{Path: path, Format: format})
		}
	}
	rep, err := learn.Learn(c, opts)
	if err != nil {
		return err
	}
	reportSources(rep, a.Verbose)

	if a.DryRun {
		fmt.Printf("Would learn %d director%s into %s:\n", len(rep.Ranked), plural(len(rep.Ranked)), rep.LearnedFile)
	} else {
		fmt.Printf("Learned %d director%s into %s:\n", len(rep.Ranked), plural(len(rep.Ranked)), rep.LearnedFile)
	}
	width := 0
	for _, r := range rep.Ranked {
		if len(r.Keyword) > width {
			width = len(r.Keyword)
		}
	}
	for _, r := range rep.Ranked {
		fmt.Printf("  %-*s  %s  (score %.2f)\n", width, r.Keyword, r.Dir, r.Score)
	}
	return nil
}

func plural(n int) string {
	if n == 1 {
		return "y"
	}
	return "ies"
}

// pin moves a learned entry into the saved configuration.
func pin(a args.Args, c *config.Config) error {
	keyword := a.Keyword
	if _, saved := c.Paths[keyword]; saved {
		return fmt.Errorf("%q is already saved in %s", keyword, c.ConfigFile)
	}
	if c.Learned == nil {
		return fmt.Errorf("%q is not a learned keyword (run `curd learn` first)", keyword)
	}
	path, ok := c.Learned.Entries[keyword]
	if !ok {
		return fmt.Errorf("%q is not a learned keyword", keyword)
	}
	c.Paths[keyword] = path
	// Save first: if removing the learned copy then fails, the entry is in
	// both files, which is harmless because saved entries win.
	if err := c.WriteConfig(); err != nil {
		return err
	}
	delete(c.Learned.Entries, keyword)
	if err := c.Learned.Write(); err != nil {
		return err
	}
	verbosef(a, "pinned %q -> %s into %s", keyword, path, c.ConfigFile)
	return nil
}

// learnOptions lists the learn options not yet on the command line.
func learnOptions(current []string) []string {
	var out []string
	for _, o := range []string{"--top", "--history", "--dry-run"} {
		if o == "--history" || !contains(current, o) {
			out = append(out, o)
		}
	}
	return out
}
