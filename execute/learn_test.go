package execute_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/dmcbane/curd/v3/args"
	"github.com/dmcbane/curd/v3/config"
	"github.com/dmcbane/curd/v3/execute"
)

// learnEnv is an isolated home directory with a saved config and a learned
// file, and the environment pointed at it so no real history is read.
type learnEnv struct {
	t    *testing.T
	home string
	rc   string
}

func newLearnEnv(t *testing.T, saved map[string]string) *learnEnv {
	home := t.TempDir()
	for _, k := range []string{"HISTFILE", "ZDOTDIR", "XDG_DATA_HOME", "XDG_STATE_HOME", "CURD_VISITS"} {
		t.Setenv(k, "")
	}
	t.Setenv("HOME", home)
	e := &learnEnv{t: t, home: home, rc: filepath.Join(home, ".curdrc")}
	var b strings.Builder
	for k, v := range saved {
		fmt.Fprintf(&b, "%s: %s\n", k, v)
	}
	if err := os.WriteFile(e.rc, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *learnEnv) dir(rel string) string {
	p := filepath.Join(e.home, rel)
	if err := os.MkdirAll(p, 0o755); err != nil {
		e.t.Fatal(err)
	}
	return p
}

// learned writes a learned file. t.TempDir is under /tmp, which the default
// excludes would filter, so excludes are cleared.
func (e *learnEnv) learned(entries map[string]string, refreshed time.Time, mutate func(*config.Learned)) {
	l := config.NewLearned(config.LearnedFilename(e.rc))
	l.Settings.Exclude = []string{}
	for k, v := range entries {
		l.Entries[k] = v
	}
	l.RefreshedAt = refreshed
	if mutate != nil {
		mutate(l)
	}
	if err := l.Write(); err != nil {
		e.t.Fatal(err)
	}
}

func (e *learnEnv) history(dirs ...string) {
	var b strings.Builder
	for i, d := range dirs {
		fmt.Fprintf(&b, "#%d\ncd %s\n", time.Now().Add(-time.Duration(len(dirs)-i)*time.Minute).Unix(), d)
	}
	if err := os.WriteFile(filepath.Join(e.home, ".bash_history"), []byte(b.String()), 0o600); err != nil {
		e.t.Fatal(err)
	}
}

// run executes a with a freshly loaded config and returns stdout, stderr and
// the command's error.
func (e *learnEnv) run(a args.Args) (stdout, stderr string, err error) {
	e.t.Helper()
	a.ConfigFile = e.rc
	c, cerr := config.NewConfig(e.rc)
	if cerr != nil {
		e.t.Fatalf("load config: %v", cerr)
	}
	stderr = captureStderr(e.t, func() {
		stdout = captureStdout(e.t, func() {
			err = execute.ExecuteCommand(a, *c)
		})
	})
	return stdout, stderr, err
}

func (e *learnEnv) reload() *config.Config {
	c, err := config.NewConfig(e.rc)
	if err != nil {
		e.t.Fatal(err)
	}
	return c
}

func TestRead_LearnedKeywordAndSavedWins(t *testing.T) {
	e := newLearnEnv(t, map[string]string{"api": "/saved/api"})
	e.learned(map[string]string{"api": "/learned/api", "web": "/w"}, time.Now(), nil)

	out, _, err := e.run(args.Args{Read: true, Keyword: "web"})
	if err != nil || out != "/w\n" {
		t.Fatalf("read web = %q, %v", out, err)
	}
	out, _, err = e.run(args.Args{Read: true, Keyword: "api"})
	if err != nil || out != "/saved/api\n" {
		t.Fatalf("read api = %q, %v", out, err)
	}
}

func TestList_MarksLearnedEntries(t *testing.T) {
	e := newLearnEnv(t, map[string]string{"proj": "/p", "default": "/d"})
	e.learned(map[string]string{"web": "/w"}, time.Now(), nil)

	out, _, err := e.run(args.Args{List: true})
	if err != nil {
		t.Fatal(err)
	}
	want := "default - /d\nproj - /p\nweb - /w (learned)\n"
	if out != want {
		t.Fatalf("ls =\n%s\nwant\n%s", out, want)
	}
	out, _, err = e.run(args.Args{List: true, KeywordsOnly: true})
	if err != nil || out != "proj  web\n" {
		t.Fatalf("ls -k = %q, %v", out, err)
	}
}

func TestRemove_LearnedEntryIsIgnoredHereafter(t *testing.T) {
	e := newLearnEnv(t, nil)
	e.learned(map[string]string{"web": "/w"}, time.Now(), nil)

	if _, _, err := e.run(args.Args{Remove: true, Keyword: "web"}); err != nil {
		t.Fatal(err)
	}
	c := e.reload()
	if _, ok := c.Learned.Entries["web"]; ok {
		t.Fatal("learned entry not removed")
	}
	if !c.Learned.IsIgnored("/w") {
		t.Fatalf("path not ignored: %v", c.Learned.Ignored)
	}
}

func TestPin(t *testing.T) {
	e := newLearnEnv(t, map[string]string{"proj": "/p"})
	e.learned(map[string]string{"web": "/w"}, time.Now(), nil)

	if _, _, err := e.run(args.Args{Pin: true, Keyword: "web"}); err != nil {
		t.Fatal(err)
	}
	c := e.reload()
	if c.Paths["web"] != "/w" {
		t.Fatalf("not saved: %v", c.Paths)
	}
	if _, ok := c.Learned.Entries["web"]; ok {
		t.Fatal("still learned")
	}

	_, _, err := e.run(args.Args{Pin: true, Keyword: "proj"})
	if err == nil || !strings.Contains(err.Error(), "already saved") {
		t.Fatalf("pin saved keyword: %v", err)
	}
	_, _, err = e.run(args.Args{Pin: true, Keyword: "nope"})
	if err == nil || !strings.Contains(err.Error(), "not a learned keyword") {
		t.Fatalf("pin unknown keyword: %v", err)
	}
}

func TestLearnCommand(t *testing.T) {
	e := newLearnEnv(t, nil)
	api := e.dir("work/api")
	web := e.dir("web")
	hist := filepath.Join(e.home, "hist")
	if err := os.WriteFile(hist, []byte("cd "+api+"\ncd "+web+"\ncd "+api+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Make the first run's defaults include no /tmp exclude.
	e.learned(nil, time.Time{}, nil)

	out, _, err := e.run(args.Args{Learn: true, DryRun: true, HistoryFiles: []string{hist}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Would learn") || !strings.Contains(out, api) || !strings.Contains(out, "api") {
		t.Fatalf("dry run output:\n%s", out)
	}
	if len(e.reload().Learned.Entries) != 0 {
		t.Fatal("dry run changed the learned file")
	}

	out, _, err = e.run(args.Args{Learn: true, Top: 1, HistoryFiles: []string{hist}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Learned 1") {
		t.Fatalf("output:\n%s", out)
	}
	c := e.reload()
	if !reflect.DeepEqual(c.Learned.Entries, map[string]string{"api": api}) || c.Learned.Settings.Top != 1 {
		t.Fatalf("learned = %+v", c.Learned)
	}
}

func TestLearnCommand_ReportsSkippedSources(t *testing.T) {
	e := newLearnEnv(t, nil)
	d := e.dir("d")
	hist := filepath.Join(e.home, "hist")
	if err := os.WriteFile(hist, []byte("cd "+d+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.learned(nil, time.Time{}, nil)
	_, stderr, err := e.run(args.Args{Learn: true, HistoryFiles: []string{filepath.Join(e.home, "missing"), hist}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr, "missing") {
		t.Fatalf("skipped source not reported on stderr: %q", stderr)
	}
}

func TestRead_LazyRefreshWhenStale(t *testing.T) {
	e := newLearnEnv(t, nil)
	fresh := e.dir("fresh")
	e.history(fresh, fresh)
	e.learned(map[string]string{"old": "/old"}, time.Now().Add(-48*time.Hour), nil)

	out, stderr, err := e.run(args.Args{Read: true, Keyword: "fresh"})
	if err != nil {
		t.Fatalf("read after refresh: %v (stderr %q)", err, stderr)
	}
	if out != fresh+"\n" {
		t.Fatalf("stdout must be exactly the path for curr: %q", out)
	}
	if time.Since(e.reload().Learned.RefreshedAt) > time.Minute {
		t.Fatal("refresh time not updated")
	}
}

func TestRead_NoRefreshWhenFresh(t *testing.T) {
	e := newLearnEnv(t, nil)
	fresh := e.dir("fresh")
	e.history(fresh)
	e.learned(map[string]string{"old": "/old"}, time.Now(), nil)

	if _, _, err := e.run(args.Args{Read: true, Keyword: "fresh"}); err == nil {
		t.Fatal("expected unknown keyword: learned entries should not have refreshed")
	}
}

func TestRead_FailedRefreshWarnsAndKeepsEntries(t *testing.T) {
	e := newLearnEnv(t, nil)
	e.learned(map[string]string{"old": "/old"}, time.Now().Add(-48*time.Hour), func(l *config.Learned) {
		l.Settings.Sources = []string{filepath.Join(e.home, "does-not-exist")}
	})
	out, stderr, err := e.run(args.Args{Read: true, Keyword: "old"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "/old\n" {
		t.Fatalf("stdout = %q", out)
	}
	if !strings.Contains(stderr, "refresh") {
		t.Fatalf("failure not reported on stderr: %q", stderr)
	}
}

func TestListKeywordsOnly_NeverRefreshes(t *testing.T) {
	// curr's tab completion runs `curd ls -k`; it must stay fast.
	e := newLearnEnv(t, nil)
	fresh := e.dir("fresh")
	e.history(fresh)
	e.learned(map[string]string{"old": "/old"}, time.Now().Add(-48*time.Hour), nil)
	out, _, err := e.run(args.Args{List: true, KeywordsOnly: true})
	if err != nil || out != "old\n" {
		t.Fatalf("ls -k = %q, %v", out, err)
	}
}

func TestClean_DropsMissingLearnedEntries(t *testing.T) {
	e := newLearnEnv(t, nil)
	keep := e.dir("keep")
	e.learned(map[string]string{"keep": keep, "gone": filepath.Join(e.home, "gone")}, time.Now(), nil)
	if _, _, err := e.run(args.Args{Clean: true}); err != nil {
		t.Fatal(err)
	}
	if got := e.reload().Learned.Entries; !reflect.DeepEqual(got, map[string]string{"keep": keep}) {
		t.Fatalf("entries = %v", got)
	}
}

func TestHookCommand(t *testing.T) {
	var err error
	out := captureStdout(t, func() { err = execute.GenerateHook("zsh") })
	if err != nil || !strings.Contains(out, "add-zsh-hook") {
		t.Fatalf("hook = %q, %v", out, err)
	}
}

func TestCompletion_IncludesLearnedKeywordsAndNewCommands(t *testing.T) {
	e := newLearnEnv(t, map[string]string{"proj": "/p"})
	e.learned(map[string]string{"web": "/w"}, time.Now(), nil)
	out, _, err := e.run(args.Args{Completion: true, Cmdline: []string{"curd", "curd"}})
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(out)
	for _, w := range []string{"proj", "web", "learn", "pin", "hook"} {
		if !contains(words, w) {
			t.Errorf("completion missing %q: %v", w, words)
		}
	}
}

// `curd get KEYWORD` is what curr runs: it must reach saved and learned
// keywords even when they are named after curd commands.
func TestGetCommand_ReservedNamedKeywords(t *testing.T) {
	e := newLearnEnv(t, map[string]string{"ls": "/saved/ls"})
	e.learned(map[string]string{"init": "/learned/init"}, time.Now(), nil)
	for kw, want := range map[string]string{"ls": "/saved/ls", "init": "/learned/init"} {
		out, _, err := e.run(args.Args{Read: true, Keyword: kw})
		if err != nil || out != want+"\n" {
			t.Errorf("get %s = %q, %v; want %q", kw, out, err, want)
		}
	}
}

func TestInitCommand(t *testing.T) {
	var err error
	out := captureStdout(t, func() { err = execute.GenerateInit("zsh", true) })
	if err != nil || !strings.Contains(out, "curd get") || !strings.Contains(out, "add-zsh-hook") {
		t.Fatalf("init = %q, %v", out, err)
	}
}

// clean says what it removed, marking learned entries, and leaves both
// files untouched when there is nothing to remove.
func TestClean_ReportsRemovalsAndSkipsNoOpWrites(t *testing.T) {
	keep := t.TempDir()
	e := newLearnEnv(t, map[string]string{"keep": keep, "gone": "/no/such/saved", "default": "/no/such/default"})
	e.learned(map[string]string{"web": "/no/such/learned", "lkeep": keep}, time.Now(), nil)
	out, _, err := e.run(args.Args{Clean: true})
	if err != nil {
		t.Fatal(err)
	}
	want := "Removed 2 entries:\n  gone  /no/such/saved\n  web   /no/such/learned  (learned)\n"
	if out != want {
		t.Errorf("clean printed %q, want %q", out, want)
	}

	files := []string{e.rc, config.LearnedFilename(e.rc)}
	stamp := time.Now().Add(-time.Hour)
	for _, f := range files {
		if err := os.Chtimes(f, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	out, _, err = e.run(args.Args{Clean: true})
	if err != nil {
		t.Fatal(err)
	}
	if out != "Nothing to clean: every saved and learned directory exists.\n" {
		t.Errorf("second clean printed %q", out)
	}
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil {
			t.Fatal(err)
		}
		if !info.ModTime().Equal(stamp) {
			t.Errorf("clean with nothing to remove rewrote %s", f)
		}
	}
}

// --verbose never changes stdout, which curr and completion consume; it adds
// a line on stderr saying what the command did.
func TestVerbose_ReportsOnStderrOnly(t *testing.T) {
	setup := func(t *testing.T) *learnEnv {
		e := newLearnEnv(t, nil)
		saved := map[string]string{"proj": e.dir("proj"), "default": e.dir("home")}
		var b strings.Builder
		for k, v := range saved {
			fmt.Fprintf(&b, "%s: %s\n", k, v)
		}
		if err := os.WriteFile(e.rc, []byte(b.String()), 0o600); err != nil {
			t.Fatal(err)
		}
		e.learned(map[string]string{"web": e.dir("web")}, time.Now(), nil)
		e.history(e.dir("a"), e.dir("a"), e.dir("b"))
		return e
	}
	cases := []struct {
		name string
		args args.Args
		want []string // substrings of the verbose stderr
	}{
		{"get saved", args.Args{Read: true, Keyword: "proj"}, []string{`"proj" ->`, "/proj", "saved in", ".curdrc"}},
		{"get learned", args.Args{Read: true, Keyword: "web"}, []string{`"web" ->`, "learned in", ".curdrc.learned"}},
		{"ls", args.Args{List: true}, []string{"2 saved", "1 learned"}},
		{"save", args.Args{Save: true, Keyword: "new"}, []string{`saved "new" ->`}},
		{"rm saved", args.Args{Remove: true, Keyword: "proj"}, []string{`removed "proj"`, ".curdrc"}},
		{"rm learned", args.Args{Remove: true, Keyword: "web"}, []string{`removed learned "web"`, "ignore"}},
		{"pin", args.Args{Pin: true, Keyword: "web"}, []string{`pinned "web" ->`}},
		{"clean", args.Args{Clean: true}, []string{"checked 2 saved and 1 learned"}},
		{"learn dry-run", args.Args{Learn: true, DryRun: true}, []string{"read ", ".bash_history", "directory visits"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Each run sets HOME, so finish one before setting up the next.
			quiet := setup(t)
			qOut, qErr, err := quiet.run(c.args)
			if err != nil {
				t.Fatal(err)
			}
			loud := setup(t)
			la := c.args
			la.Verbose = true
			lOut, lErr, err := loud.run(la)
			if err != nil {
				t.Fatal(err)
			}
			norm := func(s, home string) string { return strings.ReplaceAll(s, home, "HOME") }
			if norm(qOut, quiet.home) != norm(lOut, loud.home) {
				t.Errorf("stdout differs with -v:\n without: %q\n with:    %q", qOut, lOut)
			}
			if qErr != "" {
				t.Errorf("stderr without -v: %q", qErr)
			}
			for _, w := range c.want {
				if !strings.Contains(lErr, w) {
					t.Errorf("verbose stderr %q lacks %q", lErr, w)
				}
			}
		})
	}
}
