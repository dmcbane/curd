package execute_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/dmcbane/curd/v3/execute"
	"github.com/dmcbane/curd/v3/history"
)

func hookScript(t *testing.T, shell string) string {
	t.Helper()
	return captureStdout(t, func() {
		if err := execute.GenerateHook(shell); err != nil {
			t.Fatalf("GenerateHook(%q): %v", shell, err)
		}
	})
}

func TestGenerateHook_Shells(t *testing.T) {
	cases := map[string][]string{
		"bash":       {"__curd_track", "PROMPT_COMMAND", "CURD_NO_TRACK", "CURD_VISITS"},
		"zsh":        {"__curd_track", "add-zsh-hook chpwd", "EPOCHSECONDS", "CURD_NO_TRACK"},
		"fish":       {"__curd_track", "--on-variable PWD", "CURD_NO_TRACK"},
		"pwsh":       {"function global:prompt", "CURD_NO_TRACK", "CURD_VISITS"},
		"powershell": {"function global:prompt"},
	}
	for shell, wants := range cases {
		out := hookScript(t, shell)
		for _, w := range wants {
			if !strings.Contains(out, w) {
				t.Errorf("hook %s: missing %q", shell, w)
			}
		}
		// The hooks must never hide a failed write.
		if strings.Contains(out, "2>/dev/null") && shell != "bash" {
			t.Errorf("hook %s silences stderr", shell)
		}
	}
}

func TestGenerateHook_Errors(t *testing.T) {
	if err := execute.GenerateHook("tcsh"); err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Errorf("GenerateHook(tcsh) err = %v, want unsupported", err)
	}
	t.Setenv("SHELL", "")
	if err := execute.GenerateHook(""); err == nil || !strings.Contains(err.Error(), "detect") {
		t.Errorf("GenerateHook(\"\") err = %v, want detect error", err)
	}
	t.Setenv("SHELL", "/usr/bin/zsh")
	out := captureStdout(t, func() {
		if err := execute.GenerateHook(""); err != nil {
			t.Fatalf("GenerateHook with SHELL=zsh: %v", err)
		}
	})
	if !strings.Contains(out, "add-zsh-hook") {
		t.Errorf("detected shell did not produce zsh hook")
	}
}

// hookFixture creates directories a, b and c plus the hook script, and
// returns the root.
func hookFixture(t *testing.T, shell string) (root, script string) {
	t.Helper()
	root = t.TempDir()
	for _, d := range []string{"a", "b", "c", "state"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script = filepath.Join(root, "hook."+shell)
	if err := os.WriteFile(script, []byte(hookScript(t, shell)), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, script
}

// readVisits parses the visits log the hook wrote and returns its
// directories, failing on any malformed line.
func readVisits(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open visits log: %v", err)
	}
	defer f.Close()
	visits, bad, err := history.ParseVisitsLog(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(bad) > 0 {
		t.Fatalf("visits log has malformed lines %v", bad)
	}
	var dirs []string
	for _, v := range visits {
		if time.Since(v.When) > time.Hour || time.Until(v.When) > time.Minute {
			t.Errorf("implausible timestamp %v", v.When)
		}
		dirs = append(dirs, v.Dir)
	}
	return dirs
}

func runShell(t *testing.T, root string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = root
	// XDG_STATE_HOME exercises the hook's default CURD_VISITS location,
	// including creating the missing curd/ directory.
	cmd.Env = append(os.Environ(), "XDG_STATE_HOME="+filepath.Join(root, "state"), "CURD_VISITS=", "CURD_NO_TRACK=")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s failed: %v\n%s", name, err, out)
	}
	if len(out) > 0 {
		t.Fatalf("%s produced unexpected output:\n%s", name, out)
	}
}

func wantDirs(root string, names ...string) []string {
	var out []string
	for _, n := range names {
		out = append(out, filepath.Join(root, n))
	}
	return out
}

func TestGenerateHook_BashIntegration(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skipf("bash not installed, skipping integration test: %v", err)
	}
	root, script := hookFixture(t, "bash")
	// PROMPT_COMMAND only runs at an interactive prompt, so the script
	// calls the hook the way the prompt would, and checks that the hook
	// was chained onto (not substituted for) the existing PROMPT_COMMAND
	// and that sourcing twice does not register it twice.
	body := `set -e
unset CURD_VISITS CURD_NO_TRACK
PROMPT_COMMAND="old_cmd"
source ` + script + `
source ` + script + `
[ "$PROMPT_COMMAND" = "__curd_track;old_cmd" ] || { echo "PROMPT_COMMAND=$PROMPT_COMMAND"; exit 1; }
cd a; __curd_track
cd ../b; __curd_track; __curd_track
CURD_NO_TRACK=1; cd ../c; __curd_track
unset CURD_NO_TRACK
declare -a PROMPT_COMMAND=(first)
source ` + script + `
[ "${PROMPT_COMMAND[*]}" = "first __curd_track" ] || { echo "array PROMPT_COMMAND=${PROMPT_COMMAND[*]}"; exit 1; }
`
	runShell(t, root, "bash", "--norc", "--noprofile", "-c", body)
	got := readVisits(t, filepath.Join(root, "state", "curd", "visits"))
	if want := wantDirs(root, "a", "b"); !reflect.DeepEqual(got, want) {
		t.Fatalf("visits = %q, want %q", got, want)
	}
}

func TestGenerateHook_ZshIntegration(t *testing.T) {
	if _, err := exec.LookPath("zsh"); err != nil {
		t.Skipf("zsh not installed, skipping integration test: %v", err)
	}
	root, script := hookFixture(t, "zsh")
	body := `set -e
unset CURD_VISITS CURD_NO_TRACK
source ` + script + `
source ` + script + `
cd a
cd ../b
CURD_NO_TRACK=1
cd ../c
`
	runShell(t, root, "zsh", "-f", "-c", body)
	got := readVisits(t, filepath.Join(root, "state", "curd", "visits"))
	if want := wantDirs(root, "a", "b"); !reflect.DeepEqual(got, want) {
		t.Fatalf("visits = %q, want %q", got, want)
	}
}

func TestGenerateHook_FishIntegration(t *testing.T) {
	if _, err := exec.LookPath("fish"); err != nil {
		t.Skipf("fish not installed, skipping integration test: %v", err)
	}
	root, script := hookFixture(t, "fish")
	body := `set -e CURD_VISITS
set -e CURD_NO_TRACK
source ` + script + `
source ` + script + `
cd a
cd ../b
set -gx CURD_NO_TRACK 1
cd ../c
`
	runShell(t, root, "fish", "--no-config", "-c", body)
	got := readVisits(t, filepath.Join(root, "state", "curd", "visits"))
	if want := wantDirs(root, "a", "b"); !reflect.DeepEqual(got, want) {
		t.Fatalf("visits = %q, want %q", got, want)
	}
}

func TestGenerateHook_PwshIntegration(t *testing.T) {
	if _, err := exec.LookPath("pwsh"); err != nil {
		t.Skipf("pwsh not installed, skipping integration test: %v", err)
	}
	root, script := hookFixture(t, "pwsh")
	// The hook wraps prompt, which only runs at an interactive prompt, so
	// the script calls prompt the way the host would. Loading twice must
	// not wrap prompt twice, and the original prompt must still run.
	body := `$ErrorActionPreference = 'Stop'
Remove-Item Env:CURD_VISITS -ErrorAction SilentlyContinue
Remove-Item Env:CURD_NO_TRACK -ErrorAction SilentlyContinue
$env:LOCALAPPDATA = $null
$global:origCalls = 0
function global:prompt { $global:origCalls++; 'PS> ' }
Invoke-Expression (Get-Content -Raw -LiteralPath '` + script + `')
Invoke-Expression (Get-Content -Raw -LiteralPath '` + script + `')
Set-Location a; $null = prompt
Set-Location ../b; $null = prompt; $null = prompt
$env:CURD_NO_TRACK = '1'; Set-Location ../c; $null = prompt
if ($global:origCalls -ne 4) { [Console]::Out.WriteLine("original prompt ran $global:origCalls times"); exit 1 }
exit 0
`
	runShell(t, root, "pwsh", "-NoProfile", "-NonInteractive", "-Command", body)
	got := readVisits(t, filepath.Join(root, "state", "curd", "visits"))
	if want := wantDirs(root, "a", "b"); !reflect.DeepEqual(got, want) {
		t.Fatalf("visits = %q, want %q", got, want)
	}
}

// The visits log records every directory the user enters, so each hook must
// create its directory private to the user.
func TestGenerateHook_LogDirectoryIsPrivate(t *testing.T) {
	cases := map[string][]string{
		"bash": {"bash", "--norc", "--noprofile", "-c", "source '%s'; cd a; __curd_track"},
		"zsh":  {"zsh", "-f", "-c", "source '%s'; cd a"},
		"fish": {"fish", "--no-config", "-c", "source '%s'; cd a"},
		"pwsh": {"pwsh", "-NoProfile", "-NonInteractive", "-Command", "$env:LOCALAPPDATA = $null; Invoke-Expression (Get-Content -Raw -LiteralPath '%s'); Set-Location a; $null = prompt"},
	}
	for shell, argv := range cases {
		t.Run(shell, func(t *testing.T) {
			if _, err := exec.LookPath(argv[0]); err != nil {
				t.Skipf("%s not installed: %v", argv[0], err)
			}
			root, script := hookFixture(t, shell)
			last := len(argv) - 1
			args := append(append([]string{}, argv[1:last]...), strings.Replace(argv[last], "%s", script, 1))
			runShell(t, root, argv[0], args...)
			dir := filepath.Join(root, "state", "curd")
			info, err := os.Stat(dir)
			if err != nil {
				t.Fatal(err)
			}
			if perm := info.Mode().Perm(); perm != 0o700 {
				t.Errorf("%s hook created %s with mode %o, want 700", shell, dir, perm)
			}
			if got := readVisits(t, filepath.Join(dir, "visits")); !reflect.DeepEqual(got, wantDirs(root, "a")) {
				t.Errorf("visits = %q", got)
			}
		})
	}
}

// Windows PowerShell 5.1 has no $IsWindows/$IsLinux/$IsMacOS, so a test on
// them is always "not Windows" there (and an error under Set-StrictMode).
func TestGenerateHook_PwshAvoidsPS6OnlyVariables(t *testing.T) {
	out := hookScript(t, "pwsh")
	for _, v := range []string{"$IsWindows", "$IsLinux", "$IsMacOS"} {
		if strings.Contains(out, v) {
			t.Errorf("pwsh hook uses %s, which Windows PowerShell 5.1 lacks", v)
		}
	}
}
