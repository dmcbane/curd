package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dmcbane/curd/v3/args"
)

func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	runErr := fn()
	os.Stdout = old
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out), runErr
}

// init, hook and completions print fixed scripts and usually run from shell
// startup files, so a broken configuration must not stop them: otherwise
// every new shell would start without curr.
func TestRun_ScriptCommandsIgnoreBrokenConfig(t *testing.T) {
	dir := t.TempDir()
	rc := filepath.Join(dir, ".curdrc")
	if err := os.WriteFile(rc, []byte("{not: [valid yaml"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rc+".learned", []byte("{not: [valid yaml"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		a    args.Args
		want string
	}{
		{args.Args{Init: true, Shell: "zsh", Track: true}, "curd get"},
		{args.Args{Hook: true, Shell: "bash"}, "__curd_track"},
		{args.Args{GenerateCompletions: true, Shell: "fish"}, "complete -c curd"},
	}
	for _, c := range cases {
		c.a.ConfigFile = rc
		out, err := captureStdout(t, func() error { return run(&c.a) })
		if err != nil || !strings.Contains(out, c.want) {
			t.Errorf("run(%+v) = %v, output missing %q", c.a, err, c.want)
		}
	}
	// Commands that need the configuration still report the problem.
	a := args.Args{Read: true, Keyword: "x", ConfigFile: rc}
	if _, err := captureStdout(t, func() error { return run(&a) }); err == nil {
		t.Errorf("read with a corrupt config: expected an error")
	}
}
