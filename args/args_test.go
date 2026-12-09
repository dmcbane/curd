package args

import (
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func parse(t *testing.T, argv ...string) *Args {
	t.Helper()
	if argv == nil {
		argv = []string{} // nil would make docopt read the test binary's os.Args
	}
	a, err := parseArgv(argv, "/cfg")
	if err != nil {
		t.Fatalf("parseArgv(%q): %v", argv, err)
	}
	return a
}

func TestParse_Learn(t *testing.T) {
	a := parse(t, "learn", "--top", "5", "--history", "zsh:/h1", "--history", "/h2", "--dry-run")
	if !a.Learn || a.Read || a.Top != 5 || !a.DryRun {
		t.Fatalf("got %+v", a)
	}
	if !reflect.DeepEqual(a.HistoryFiles, []string{"zsh:/h1", "/h2"}) {
		t.Fatalf("HistoryFiles = %q", a.HistoryFiles)
	}
	if a.ConfigFile != "/cfg" {
		t.Fatalf("ConfigFile = %q", a.ConfigFile)
	}
}

func TestParse_LearnDefaults(t *testing.T) {
	a := parse(t, "learn")
	if !a.Learn || a.Top != 0 || a.DryRun || len(a.HistoryFiles) != 0 {
		t.Fatalf("got %+v", a)
	}
}

func TestParse_LearnBadTop(t *testing.T) {
	for _, top := range []string{"x", "0", "-3"} {
		if _, err := parseArgv([]string{"learn", "--top", top}, "/cfg"); err == nil {
			t.Errorf("--top %s: expected error", top)
		}
	}
}

func TestParse_Pin(t *testing.T) {
	a := parse(t, "pin", "api")
	if !a.Pin || a.Read || a.Keyword != "api" {
		t.Fatalf("got %+v", a)
	}
}

func TestParse_Hook(t *testing.T) {
	a := parse(t, "hook", "zsh")
	if !a.Hook || a.Read || a.Shell != "zsh" {
		t.Fatalf("got %+v", a)
	}
	a = parse(t, "hook")
	if !a.Hook || a.Shell != "" {
		t.Fatalf("got %+v", a)
	}
}

func TestParse_ExistingCommandsStillWork(t *testing.T) {
	if a := parse(t, "proj"); !a.Read || a.Keyword != "proj" {
		t.Errorf("read: %+v", a)
	}
	if a := parse(t); !a.Read || a.Keyword != "default" {
		t.Errorf("default read: %+v", a)
	}
	if a := parse(t, "ls", "-k"); !a.List || !a.KeywordsOnly || a.Read {
		t.Errorf("ls: %+v", a)
	}
	if a := parse(t, "save", "x", "--dir", "/d"); !a.Save || a.Directory != "/d" {
		t.Errorf("save: %+v", a)
	}
	if a := parse(t, "completions", "fish"); !a.GenerateCompletions || a.Shell != "fish" || a.Read {
		t.Errorf("completions: %+v", a)
	}
}

func TestParse_HelpAndVersionRequestExit(t *testing.T) {
	for _, argv := range [][]string{{"help"}, {"version"}} {
		_, err := parseArgv(argv, "/cfg")
		if !errors.Is(err, ErrExit) {
			t.Errorf("%q: err = %v, want ErrExit", argv, err)
		}
	}
}

func TestParse_Get(t *testing.T) {
	a := parse(t, "get", "proj")
	if !a.Read || a.Keyword != "proj" {
		t.Fatalf("get proj: %+v", a)
	}
	a = parse(t, "get")
	if !a.Read || a.Keyword != "default" {
		t.Fatalf("bare get: %+v", a)
	}
	a = parse(t, "get", "proj", "--config", "/other")
	if !a.Read || a.Keyword != "proj" || a.ConfigFile != "/other" {
		t.Fatalf("get with --config: %+v", a)
	}
}

// curr always runs `curd get`, so every reserved word must still be usable
// as a keyword there.
func TestParse_GetReservedKeywords(t *testing.T) {
	for _, kw := range []string{"ls", "list", "learn", "pin", "hook", "init", "get", "save", "rm", "clean", "help", "version", "completions"} {
		a := parse(t, "get", kw)
		if !a.Read || a.Keyword != kw || a.List || a.Learn || a.Pin || a.Hook || a.Init || a.Save || a.Remove || a.Clean {
			t.Errorf("get %s: %+v", kw, a)
		}
	}
}

func TestParse_Init(t *testing.T) {
	a := parse(t, "init", "zsh", "--track")
	if !a.Init || a.Read || a.Shell != "zsh" || !a.Track {
		t.Fatalf("got %+v", a)
	}
	a = parse(t, "init")
	if !a.Init || a.Read || a.Shell != "" || a.Track {
		t.Fatalf("got %+v", a)
	}
}

// The verbose dump must never reach stdout: curr cds to whatever curd get
// prints there.
func TestLogVerbose_WritesToStderrOnly(t *testing.T) {
	oldOut, oldErr := os.Stdout, os.Stderr
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout, os.Stderr = outW, errW
	logVerbose(&Args{Verbose: true, Keyword: "proj", Read: true})
	os.Stdout, os.Stderr = oldOut, oldErr
	outW.Close()
	errW.Close()
	stdout, _ := io.ReadAll(outR)
	stderr, _ := io.ReadAll(errR)
	if len(stdout) != 0 {
		t.Errorf("verbose dump wrote to stdout: %q", stdout)
	}
	if !strings.Contains(string(stderr), "Keyword:") || !strings.Contains(string(stderr), "proj") {
		t.Errorf("verbose dump missing from stderr: %q", stderr)
	}
}
