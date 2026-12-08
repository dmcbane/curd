package config_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/dmcbane/curd/v3/config"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestLearnedFilename(t *testing.T) {
	if got := config.LearnedFilename("/home/u/.curdrc"); got != "/home/u/.curdrc.learned" {
		t.Fatalf("LearnedFilename = %q", got)
	}
}

func TestNewConfig_NoLearnedFileMeansLearningOff(t *testing.T) {
	dir := t.TempDir()
	rc := filepath.Join(dir, ".curdrc")
	writeFile(t, rc, "proj: /p\n")
	c, err := config.NewConfig(rc)
	if err != nil {
		t.Fatal(err)
	}
	if c.Learned != nil {
		t.Fatalf("expected Learned == nil when no .learned file exists, got %+v", c.Learned)
	}
}

func TestNewConfig_ReadsLearnedFileWithDefaults(t *testing.T) {
	dir := t.TempDir()
	rc := filepath.Join(dir, ".curdrc")
	writeFile(t, rc, "proj: /p\n")
	writeFile(t, config.LearnedFilename(rc), "entries:\n  api: /w/api\n")
	c, err := config.NewConfig(rc)
	if err != nil {
		t.Fatal(err)
	}
	if c.Learned == nil {
		t.Fatal("expected Learned to be loaded")
	}
	l := c.Learned
	if l.Settings.Top != config.DefaultTop {
		t.Errorf("Top = %d, want default %d", l.Settings.Top, config.DefaultTop)
	}
	if l.MaxAge() != 24*time.Hour {
		t.Errorf("MaxAge = %v, want 24h", l.MaxAge())
	}
	if !reflect.DeepEqual(l.Settings.Sources, []string{"auto"}) {
		t.Errorf("Sources = %v, want [auto]", l.Settings.Sources)
	}
	if len(l.Settings.Exclude) == 0 {
		t.Errorf("expected default excludes")
	}
	if l.Entries["api"] != "/w/api" {
		t.Errorf("entries not loaded: %v", l.Entries)
	}
}

func TestNewConfig_CorruptLearnedFileIsAnError(t *testing.T) {
	dir := t.TempDir()
	rc := filepath.Join(dir, ".curdrc")
	lf := config.LearnedFilename(rc)
	writeFile(t, lf, "entries: [this is: not a map\n")
	if _, err := config.NewConfig(rc); err == nil {
		t.Fatal("expected error for corrupt learned file")
	}
	// The file must not have been reset.
	data, err := os.ReadFile(lf)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "not a map") {
		t.Fatalf("corrupt learned file was modified: %q", data)
	}
}

func TestNewConfig_InvalidLearnedSettings(t *testing.T) {
	for name, content := range map[string]string{
		"negative top": "settings:\n  top: -1\n",
		"bad max_age":  "settings:\n  max_age: soon\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			rc := filepath.Join(dir, ".curdrc")
			writeFile(t, config.LearnedFilename(rc), content)
			if _, err := config.NewConfig(rc); err == nil {
				t.Fatalf("expected error for %s", name)
			}
		})
	}
}

func TestLearned_WriteRoundTripAndPermissions(t *testing.T) {
	dir := t.TempDir()
	lf := filepath.Join(dir, "x.learned")
	l := config.NewLearned(lf)
	l.Settings.Top = 3
	l.Entries["api"] = "/w/api"
	l.Ignored = []string{"/scratch"}
	l.Visits["/w/api"] = config.DirStat{Score: 2.5, AsOf: time.Unix(1700000000, 0).UTC()}
	l.RefreshedAt = time.Unix(1700000100, 0).UTC()
	if err := l.Write(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(lf)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("perm = %o, want 600", perm)
	}
	got, err := config.ReadLearned(lf)
	if err != nil {
		t.Fatal(err)
	}
	if got.Settings.Top != 3 || got.Entries["api"] != "/w/api" || got.Ignored[0] != "/scratch" {
		t.Errorf("round trip mismatch: %+v", got)
	}
	if v := got.Visits["/w/api"]; v.Score != 2.5 || !v.AsOf.Equal(time.Unix(1700000000, 0)) {
		t.Errorf("visits mismatch: %+v", v)
	}
	if !got.RefreshedAt.Equal(l.RefreshedAt) {
		t.Errorf("RefreshedAt = %v", got.RefreshedAt)
	}
}

func TestReadLearned_MissingFileReturnsNil(t *testing.T) {
	l, err := config.ReadLearned(filepath.Join(t.TempDir(), "nope"))
	if err != nil || l != nil {
		t.Fatalf("ReadLearned(missing) = %v, %v; want nil, nil", l, err)
	}
}

func TestConfig_LookupSavedWins(t *testing.T) {
	c := config.Config{
		Paths:   map[string]string{"api": "/saved/api", "proj": "/p"},
		Learned: &config.Learned{Entries: map[string]string{"api": "/learned/api", "web": "/w"}},
	}
	cases := []struct {
		kw          string
		path        string
		learned, ok bool
	}{
		{"api", "/saved/api", false, true},
		{"proj", "/p", false, true},
		{"web", "/w", true, true},
		{"none", "", false, false},
	}
	for _, tc := range cases {
		p, learned, ok := c.Lookup(tc.kw)
		if p != tc.path || learned != tc.learned || ok != tc.ok {
			t.Errorf("Lookup(%q) = %q,%v,%v; want %q,%v,%v", tc.kw, p, learned, ok, tc.path, tc.learned, tc.ok)
		}
	}
	all := c.AllPaths()
	want := map[string]string{"api": "/saved/api", "proj": "/p", "web": "/w"}
	if !reflect.DeepEqual(all, want) {
		t.Errorf("AllPaths = %v, want %v", all, want)
	}
}

func TestConfig_LookupWithoutLearned(t *testing.T) {
	c := config.Config{Paths: map[string]string{"a": "/a"}}
	if p, learned, ok := c.Lookup("a"); p != "/a" || learned || !ok {
		t.Errorf("Lookup = %q,%v,%v", p, learned, ok)
	}
	if !reflect.DeepEqual(c.AllPaths(), map[string]string{"a": "/a"}) {
		t.Errorf("AllPaths = %v", c.AllPaths())
	}
}

func TestLearned_WriteIsAtomic(t *testing.T) {
	dir := t.TempDir()
	lf := filepath.Join(dir, "x.learned")
	writeFile(t, lf, "old contents that must be fully replaced\n")
	if err := os.Chmod(lf, 0644); err != nil {
		t.Fatal(err)
	}
	l := config.NewLearned(lf)
	l.Entries["api"] = "/w/api"
	if err := l.Write(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("temporary files left behind: %v", names)
	}
	info, err := os.Stat(lf)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("perm = %o, want 600", perm)
	}
	got, err := config.ReadLearned(lf)
	if err != nil || got.Entries["api"] != "/w/api" {
		t.Fatalf("reload = %+v, %v", got, err)
	}
}

func TestLearned_WriteFailureLeavesOriginal(t *testing.T) {
	dir := t.TempDir()
	lf := filepath.Join(dir, "x.learned")
	writeFile(t, lf, "entries:\n  keep: /k\n")
	if err := os.Chmod(dir, 0500); err != nil { // no new files in dir
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0700)
	l := config.NewLearned(lf)
	if err := l.Write(); err == nil {
		t.Skip("directory permissions not enforced (running as root?)")
	}
	data, err := os.ReadFile(lf)
	if err != nil || !strings.Contains(string(data), "keep") {
		t.Fatalf("original damaged: %q, %v", data, err)
	}
}
