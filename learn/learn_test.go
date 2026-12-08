package learn

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/dmcbane/curd/v3/config"
	"github.com/dmcbane/curd/v3/history"
)

var now = time.Unix(1800000000, 0).UTC()

func TestDecay(t *testing.T) {
	if d := decay(0); d != 1 {
		t.Errorf("decay(0) = %v", d)
	}
	if d := decay(HalfLife); math.Abs(d-0.5) > 1e-9 {
		t.Errorf("decay(HalfLife) = %v", d)
	}
	if d := decay(-time.Hour); d != 1 {
		t.Errorf("future visits must not count more than present ones: %v", d)
	}
}

type fixture struct {
	t    *testing.T
	home string
	rc   string
}

func newFixture(t *testing.T) *fixture {
	// t.TempDir lives under /tmp, which the default excludes filter out.
	saved := config.DefaultExclude
	config.DefaultExclude = []string{"/proc"}
	t.Cleanup(func() { config.DefaultExclude = saved })
	home := t.TempDir()
	return &fixture{t: t, home: home, rc: filepath.Join(home, ".curdrc")}
}

func (f *fixture) dir(rel string) string {
	p := filepath.Join(f.home, rel)
	if err := os.MkdirAll(p, 0o755); err != nil {
		f.t.Fatal(err)
	}
	return p
}

func (f *fixture) write(rel, content string) string {
	p := filepath.Join(f.home, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		f.t.Fatal(err)
	}
	return p
}

func (f *fixture) config(saved string) *config.Config {
	f.write(".curdrc", saved)
	c, err := config.NewConfig(f.rc)
	if err != nil {
		f.t.Fatal(err)
	}
	return c
}

func (f *fixture) env() history.Env { return history.Env{Home: f.home} }

// bashLines builds a timestamped bash history visiting dirs, one per hour
// ending at now.
func bashLines(dirs ...string) string {
	var b strings.Builder
	for i, d := range dirs {
		fmt.Fprintf(&b, "#%d\ncd %s\n", now.Add(-time.Duration(len(dirs)-i)*time.Hour).Unix(), d)
	}
	return b.String()
}

func keys(m map[string]string) []string {
	var k []string
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}

func TestLearn_RanksFiltersAndNames(t *testing.T) {
	f := newFixture(t)
	apiA := f.dir("work/api")
	apiB := f.dir("play/api")
	web := f.dir("web")
	saved := f.dir("saved")
	ignored := f.dir("ignored")
	excluded := f.dir("scratch/tmp1")
	once := f.dir("once")
	f.write(".bash_history", bashLines(
		apiA, apiA, apiA, apiA,
		apiB, apiB, apiB,
		web, web,
		saved, saved, saved, saved, saved, // saved already: never learned
		ignored, ignored, ignored, ignored, ignored,
		excluded, excluded, excluded, excluded, excluded,
		f.home, f.home, f.home, f.home, f.home, f.home, // home: never learned
		"/", "/", "/", "/", "/", "/", "/",
		filepath.Join(f.home, "gone"), filepath.Join(f.home, "gone"),
		once,
	))
	c := f.config("s: " + saved + "\n")
	l := config.NewLearned(config.LearnedFilename(f.rc))
	l.Ignored = []string{ignored}
	l.Settings.Exclude = []string{filepath.Join(f.home, "scratch")}
	l.Settings.Top = 3
	c.Learned = l

	rep, err := Learn(c, Options{Env: f.env(), Now: now})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"api": apiA, "play-api": apiB, "web": web}
	if !reflect.DeepEqual(c.Learned.Entries, want) {
		t.Fatalf("entries = %v, want %v", c.Learned.Entries, want)
	}
	if len(rep.Ranked) != 3 || rep.Ranked[0].Dir != apiA || rep.Ranked[0].Score <= rep.Ranked[1].Score {
		t.Fatalf("ranked = %+v", rep.Ranked)
	}
	// The learned file was written and reloads identically.
	reloaded, err := config.ReadLearned(config.LearnedFilename(f.rc))
	if err != nil || reloaded == nil {
		t.Fatalf("reload learned: %v %v", reloaded, err)
	}
	if !reflect.DeepEqual(reloaded.Entries, want) || !reloaded.RefreshedAt.Equal(now) {
		t.Fatalf("reloaded = %+v", reloaded)
	}
}

func TestLearn_FirstRunCreatesLearnedFile(t *testing.T) {
	f := newFixture(t)
	d := f.dir("proj")
	f.write(".zsh_history", fmt.Sprintf(": %d:0;cd %s\n", now.Unix()-60, d))
	c := f.config("")
	if c.Learned != nil {
		t.Fatal("precondition: no learned file")
	}
	if _, err := Learn(c, Options{Env: f.env(), Now: now}); err != nil {
		t.Fatal(err)
	}
	if c.Learned == nil || c.Learned.Entries["proj"] != d {
		t.Fatalf("learned = %+v", c.Learned)
	}
	if _, err := os.Stat(config.LearnedFilename(f.rc)); err != nil {
		t.Fatalf("learned file not written: %v", err)
	}
}

func TestLearn_StickyKeywords(t *testing.T) {
	f := newFixture(t)
	d := f.dir("code/api")
	f.write(".bash_history", bashLines(d))
	c := f.config("")
	c.Learned = config.NewLearned(config.LearnedFilename(f.rc))
	c.Learned.Entries["myapi"] = d
	if _, err := Learn(c, Options{Env: f.env(), Now: now}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c.Learned.Entries, map[string]string{"myapi": d}) {
		t.Fatalf("entries = %v", c.Learned.Entries)
	}
}

func TestLearn_TopFlagPersists(t *testing.T) {
	f := newFixture(t)
	var dirs []string
	for i := 0; i < 5; i++ {
		dirs = append(dirs, f.dir(fmt.Sprintf("d%d", i)))
	}
	f.write(".bash_history", bashLines(dirs...))
	c := f.config("")
	if _, err := Learn(c, Options{Env: f.env(), Now: now, Top: 2}); err != nil {
		t.Fatal(err)
	}
	if len(c.Learned.Entries) != 2 || c.Learned.Settings.Top != 2 {
		t.Fatalf("entries=%v top=%d", c.Learned.Entries, c.Learned.Settings.Top)
	}
	// The most recent visits win when counts tie.
	if got := keys(c.Learned.Entries); !reflect.DeepEqual(got, []string{"d3", "d4"}) {
		t.Fatalf("keywords = %v", got)
	}
}

func TestLearn_ConsumesVisitsLog(t *testing.T) {
	f := newFixture(t)
	a := f.dir("a")
	b := f.dir("b")
	logPath := history.VisitsLogPath(f.env())
	f.write(strings.TrimPrefix(logPath, f.home+"/"), fmt.Sprintf("%d\t%s\n%d\t%s\n%d\t%s\n", now.Unix(), a, now.Unix(), a, now.Unix(), b))
	// A leftover from an interrupted run is picked up too.
	f.write(strings.TrimPrefix(logPath, f.home+"/")+".consuming-1", fmt.Sprintf("%d\t%s\n", now.Unix(), b))
	c := f.config("")

	// Dry run: ranks, but consumes and writes nothing.
	rep, err := Learn(c, Options{Env: f.env(), Now: now, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Ranked) != 2 {
		t.Fatalf("dry run ranked %+v", rep.Ranked)
	}
	if _, err := os.Stat(logPath); err != nil {
		t.Fatalf("dry run consumed the log: %v", err)
	}
	if _, err := os.Stat(config.LearnedFilename(f.rc)); !os.IsNotExist(err) {
		t.Fatalf("dry run wrote the learned file: %v", err)
	}

	if _, err := Learn(c, Options{Env: f.env(), Now: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(logPath); !os.IsNotExist(err) {
		t.Fatalf("visits log not consumed: %v", err)
	}
	if m, _ := filepath.Glob(logPath + ".consuming*"); len(m) != 0 {
		t.Fatalf("consumed files left behind: %v", m)
	}
	if got := c.Learned.Visits[a].Score; math.Abs(got-2) > 1e-9 {
		t.Fatalf("visit score for a = %v, want 2", got)
	}

	// A later run with an empty log still knows a and b from the stored
	// scores, decayed by one half-life.
	later := now.Add(HalfLife)
	if _, err := Learn(c, Options{Env: f.env(), Now: later, Sources: []history.Source{}}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c.Learned.Entries, map[string]string{"a": a, "b": b}) {
		t.Fatalf("entries = %v", c.Learned.Entries)
	}
	if got := c.Learned.Visits[a].Score; math.Abs(got-1) > 1e-9 {
		t.Fatalf("decayed score = %v, want 1", got)
	}
}

func TestLearn_NoHistoryIsAnError(t *testing.T) {
	f := newFixture(t)
	c := f.config("")
	_, err := Learn(c, Options{Env: f.env(), Now: now})
	if err == nil {
		t.Fatal("expected error when no history exists")
	}
	if !strings.Contains(err.Error(), ".bash_history") {
		t.Fatalf("error should name searched locations: %v", err)
	}
}

func TestLearn_UnreadableSourceIsReported(t *testing.T) {
	f := newFixture(t)
	d := f.dir("proj")
	good := f.write("hist", bashLines(d))
	missing := filepath.Join(f.home, "missing_history")
	c := f.config("")
	rep, err := Learn(c, Options{Env: f.env(), Now: now, Sources: []history.Source{
		{Path: missing, Format: history.FormatBash},
		{Path: good, Format: history.FormatBash},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Sources[0].Err == nil || rep.Sources[1].Err != nil {
		t.Fatalf("source reports = %+v", rep.Sources)
	}
	if c.Learned.Entries["proj"] != d {
		t.Fatalf("entries = %v", c.Learned.Entries)
	}

	// When every source fails, Learn fails.
	_, err = Learn(c, Options{Env: f.env(), Now: now, Sources: []history.Source{{Path: missing}}})
	if err == nil {
		t.Fatal("expected error when every source fails")
	}
}

func TestLearn_UntimestampedHistoryFavorsRecentLines(t *testing.T) {
	f := newFixture(t)
	old := f.dir("old")
	recent := f.dir("recent")
	// old appears twice but long ago; recent once at the end.
	f.write("plain", "cd "+old+"\ncd "+old+"\n"+strings.Repeat("ls\n", 200)+"cd "+recent+"\ncd "+recent+"\n")
	c := f.config("")
	rep, err := Learn(c, Options{Env: f.env(), Now: now, Sources: []history.Source{{Path: filepath.Join(f.home, "plain")}}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Ranked[0].Dir != recent {
		t.Fatalf("ranked = %+v", rep.Ranked)
	}
}
