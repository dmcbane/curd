package execute_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dmcbane/curd/v3/execute"
)

func initScript(t *testing.T, shell string, track bool) string {
	t.Helper()
	return captureStdout(t, func() {
		if err := execute.GenerateInit(shell, track); err != nil {
			t.Fatalf("GenerateInit(%q, %v): %v", shell, track, err)
		}
	})
}

func TestGenerateInit_Shells(t *testing.T) {
	cases := map[string][]string{
		"bash":       {"curr()", "curd get", "complete -F", "curd ls -k"},
		"zsh":        {"curr()", "curd get", "compdef", "curd ls -k"},
		"fish":       {"function curr", "curd get", "complete -c curr", "curd ls -k"},
		"pwsh":       {"function global:curr", "curd get", "Register-ArgumentCompleter", "curd ls -k"},
		"powershell": {"function global:curr"},
	}
	for shell, wants := range cases {
		out := initScript(t, shell, false)
		for _, w := range wants {
			if !strings.Contains(out, w) {
				t.Errorf("init %s: missing %q", shell, w)
			}
		}
		if strings.Contains(out, "CURD_VISITS") {
			t.Errorf("init %s without --track includes the tracking hook", shell)
		}
		tracked := initScript(t, shell, true)
		if !strings.Contains(tracked, "CURD_VISITS") || !strings.Contains(tracked, "curd get") {
			t.Errorf("init %s --track must include both curr and the tracking hook", shell)
		}
	}
}

func TestGenerateInit_Errors(t *testing.T) {
	err := execute.GenerateInit("tcsh", false)
	if err == nil || !strings.Contains(err.Error(), "unsupported") || !strings.Contains(err.Error(), "curr.csh") {
		t.Errorf("GenerateInit(tcsh) err = %v, want unsupported pointing at curr.csh", err)
	}
	t.Setenv("SHELL", "")
	if err := execute.GenerateInit("", false); err == nil || !strings.Contains(err.Error(), "detect") {
		t.Errorf("GenerateInit(\"\") err = %v, want detect error", err)
	}
	t.Setenv("SHELL", "/bin/fish")
	if out := initScript(t, "", false); !strings.Contains(out, "function curr") {
		t.Errorf("detected shell did not produce fish init")
	}
}

// stubCurd is a fake curd that answers `get` the way the real one does:
// a path on stdout, or a message on stderr and a non-zero exit.
const stubCurd = `#!/bin/sh
[ "$1 $2" = "ls -k" ] && { echo "ls  proj  learn"; exit 0; }
[ "$1" = get ] || { echo "stub: expected get, got: $*" >&2; exit 2; }
case "$2" in
  "") echo "$STUB_ROOT/home" ;;
  ls) echo "$STUB_ROOT/with space" ;;
  missing) echo "missing does not exist in cfg" >&2; exit 1 ;;
  empty) exit 0 ;;
  *) echo "stub: unexpected keyword $2" >&2; exit 2 ;;
esac
`

// stubFixture creates the directories curr moves between and a stub curd
// on PATH, and returns the root and the environment to run a shell with.
func stubFixture(t *testing.T) (root string, env []string) {
	t.Helper()
	root = t.TempDir()
	for _, d := range []string{"home", "with space", "bin", "state"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "bin", "curd"), []byte(stubCurd), 0o755); err != nil {
		t.Fatal(err)
	}
	env = append(os.Environ(),
		"PATH="+filepath.Join(root, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"STUB_ROOT="+root)
	return root, env
}

// initFixture is stubFixture plus the generated init script for shell.
func initFixture(t *testing.T, shell string) (root, script string, env []string) {
	t.Helper()
	root, env = stubFixture(t)
	script = filepath.Join(root, "init."+shell)
	if err := os.WriteFile(script, []byte(initScript(t, shell, false)), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, script, env
}

func runInitShell(t *testing.T, root string, env []string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = root
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s failed: %v\n%s", name, err, out)
	}
	if len(out) > 0 {
		t.Fatalf("%s produced unexpected output:\n%s", name, out)
	}
}

// posixCurrChecks exercises curr in bash and zsh: a keyword that clashes
// with a curd command, the default, a failed lookup (message kept, exit
// status non-zero, directory unchanged) and an empty answer.
const posixCurrChecks = `
fail() { echo "FAIL: $*"; exit 1; }
curr ls || fail "curr ls returned $?"
[ "$PWD" = "$STUB_ROOT/with space" ] || fail "curr ls went to $PWD"
curr || fail "curr returned $?"
[ "$PWD" = "$STUB_ROOT/home" ] || fail "curr went to $PWD"
msg=$(curr missing 2>&1) && fail "curr missing succeeded"
[ "$msg" = "missing does not exist in cfg" ] || fail "curr missing said: $msg"
curr missing 2>/dev/null && fail "curr missing succeeded"
[ "$PWD" = "$STUB_ROOT/home" ] || fail "failed lookup moved to $PWD"
curr empty && fail "curr empty succeeded"
[ "$PWD" = "$STUB_ROOT/home" ] || fail "empty answer moved to $PWD"
exit 0
`

func TestGenerateInit_BashIntegration(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skipf("bash not installed, skipping integration test: %v", err)
	}
	root, script, env := initFixture(t, "bash")
	runInitShell(t, root, env, "bash", "--norc", "--noprofile", "-c", "source '"+script+"'"+posixCurrChecks)
}

func TestGenerateInit_ZshIntegration(t *testing.T) {
	if _, err := exec.LookPath("zsh"); err != nil {
		t.Skipf("zsh not installed, skipping integration test: %v", err)
	}
	root, script, env := initFixture(t, "zsh")
	// With compinit loaded, as in a normal interactive setup.
	body := "autoload -Uz compinit && compinit -u -D\nsource '" + script + "'" + posixCurrChecks
	runInitShell(t, root, env, "zsh", "-f", "-c", body)
	// Without compinit the function must still load, with a zero status so
	// eval "$(curd init zsh)" does not look like a failure, and work.
	runInitShell(t, root, env, "zsh", "-f", "-c", "source '"+script+"' || { echo \"init returned $?\"; exit 1; }"+posixCurrChecks)
}

func TestGenerateInit_FishIntegration(t *testing.T) {
	if _, err := exec.LookPath("fish"); err != nil {
		t.Skipf("fish not installed, skipping integration test: %v", err)
	}
	root, script, env := initFixture(t, "fish")
	body := "source '" + script + "'\n" + fishCurrChecks
	runInitShell(t, root, env, "fish", "--no-config", "-c", body)
}

const fishCurrChecks = `function fail; echo "FAIL: $argv"; exit 1; end
curr ls; or fail "curr ls returned $status"
test "$PWD" = "$STUB_ROOT/with space"; or fail "curr ls went to $PWD"
curr; or fail "curr returned $status"
test "$PWD" = "$STUB_ROOT/home"; or fail "curr went to $PWD"
set -l msg (curr missing 2>&1); and fail "curr missing succeeded"
test "$msg" = "missing does not exist in cfg"; or fail "curr missing said: $msg"
curr missing 2>/dev/null; and fail "curr missing succeeded"
test "$PWD" = "$STUB_ROOT/home"; or fail "failed lookup moved to $PWD"
curr empty; and fail "curr empty succeeded"
test "$PWD" = "$STUB_ROOT/home"; or fail "empty answer moved to $PWD"
exit 0
`

// The curr.* files in the repository root are for users who copy rather
// than eval; they must behave like the generated scripts.
func TestStaticCurrFiles(t *testing.T) {
	repo, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ shell, file, body string }{
		{"bash", "curr.sh", "source '%s'" + posixCurrChecks},
		{"zsh", "curr.zsh", "autoload -Uz compinit && compinit -u -D\nsource '%s'" + posixCurrChecks},
		{"fish", "curr.fish", "source '%s'\n" + fishCurrChecks},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			if _, err := exec.LookPath(c.shell); err != nil {
				t.Skipf("%s not installed: %v", c.shell, err)
			}
			root, _, env := initFixture(t, c.shell)
			body := strings.Replace(c.body, "%s", filepath.Join(repo, c.file), 1)
			flags := map[string][]string{"bash": {"--norc", "--noprofile"}, "zsh": {"-f"}, "fish": {"--no-config"}}[c.shell]
			runInitShell(t, root, env, c.shell, append(flags, "-c", body)...)
		})
	}
}

// pwshCurrChecks mirrors posixCurrChecks for PowerShell, plus keyword
// completion through PowerShell's own completion engine.
const pwshCurrChecks = `
$ErrorActionPreference = 'Stop'
function Fail($m) { [Console]::Out.WriteLine("FAIL: $m"); exit 1 }
$root = $env:STUB_ROOT
curr ls
if ((Get-Location).Path -ne (Join-Path $root 'with space')) { Fail "curr ls went to $(Get-Location)" }
curr
if ((Get-Location).Path -ne (Join-Path $root 'home')) { Fail "curr went to $(Get-Location)" }
$msg = curr missing 2>&1 | Out-String
if ($msg.Trim() -ne 'missing does not exist in cfg') { Fail "curr missing said: [$msg]" }
if ($LASTEXITCODE -eq 0) { Fail 'curr missing left LASTEXITCODE 0' }
curr missing 2>$null
if ((Get-Location).Path -ne (Join-Path $root 'home')) { Fail "failed lookup moved to $(Get-Location)" }
$err = $null
try { curr empty } catch { $err = $_ }
if (-not $err) { Fail 'curr empty reported no error' }
if ((Get-Location).Path -ne (Join-Path $root 'home')) { Fail "empty answer moved to $(Get-Location)" }
$c = TabExpansion2 -inputScript 'curr l' -cursorColumn 6
$got = ($c.CompletionMatches | ForEach-Object CompletionText) -join ','
if ($got -ne 'ls,learn') { Fail "completion for 'curr l' = [$got]" }
exit 0
`

func pwshOrSkip(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("pwsh"); err != nil {
		t.Skipf("pwsh not installed, skipping integration test: %v", err)
	}
}

var pwshFlags = []string{"-NoProfile", "-NonInteractive", "-Command"}

func TestGenerateInit_PwshIntegration(t *testing.T) {
	pwshOrSkip(t)
	root, script, env := initFixture(t, "pwsh")
	// Loaded exactly as documented: Invoke-Expression on the script text.
	body := "Invoke-Expression (Get-Content -Raw -LiteralPath '" + script + "')\n" + pwshCurrChecks
	runInitShell(t, root, env, "pwsh", append(pwshFlags, body)...)
}

func TestStaticCurrPs1(t *testing.T) {
	pwshOrSkip(t)
	repo, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	root, _, env := initFixture(t, "pwsh")
	body := ". '" + filepath.Join(repo, "curr.ps1") + "'\n" + pwshCurrChecks
	runInitShell(t, root, env, "pwsh", append(pwshFlags, body)...)
}

// tcshCurrChecks mirrors posixCurrChecks for csh/tcsh. It runs from a file:
// tcsh expands aliases when it parses a line, so an alias sourced earlier
// on the same -c line would not exist yet.
const tcshCurrChecks = `
curr ls
if ($status != 0) then
  echo "FAIL: curr ls status"
  exit 1
endif
if ("$cwd" != "$STUB_ROOT/with space") then
  echo "FAIL: curr ls went to $cwd"
  exit 1
endif
curr
if ("$cwd" != "$STUB_ROOT/home") then
  echo "FAIL: curr went to $cwd"
  exit 1
endif
curr missing >& "$STUB_ROOT/msg"
if ($status == 0) then
  echo "FAIL: curr missing succeeded"
  exit 1
endif
if ("` + "`cat \"$STUB_ROOT/msg\"`" + `" != "missing does not exist in cfg") then
  echo "FAIL: curr missing said: ` + "`cat \"$STUB_ROOT/msg\"`" + `"
  exit 1
endif
if ("$cwd" != "$STUB_ROOT/home") then
  echo "FAIL: failed lookup moved to $cwd"
  exit 1
endif
curr empty
if ($status == 0) then
  echo "FAIL: curr empty succeeded"
  exit 1
endif
if ("$cwd" != "$STUB_ROOT/home") then
  echo "FAIL: empty answer moved to $cwd"
  exit 1
endif
exit 0
`

func TestStaticCurrCsh(t *testing.T) {
	if _, err := exec.LookPath("tcsh"); err != nil {
		t.Skipf("tcsh not installed, skipping integration test: %v", err)
	}
	repo, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	root, env := stubFixture(t)
	script := filepath.Join(root, "checks.csh")
	body := "source '" + filepath.Join(repo, "curr.csh") + "'\n" + tcshCurrChecks
	if err := os.WriteFile(script, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	runInitShell(t, root, env, "tcsh", "-f", script)
}

// wineImage runs cmd.exe for TestStaticCurrBat. The test never pulls it:
// run "podman pull docker.io/scottyhardy/docker-wine" once to enable it.
const wineImage = "docker.io/scottyhardy/docker-wine"

// TestStaticCurrBat runs curr.bat in cmd.exe under Wine against a real
// curd.exe cross-compiled from this tree. The checks live in
// testdata/curr_bat_checks.bat.
func TestStaticCurrBat(t *testing.T) {
	if _, err := exec.LookPath("podman"); err != nil {
		t.Skipf("podman not installed, skipping cmd.exe test: %v", err)
	}
	if err := exec.Command("podman", "image", "exists", wineImage).Run(); err != nil {
		t.Skipf("%s not pulled, skipping cmd.exe test: %v", wineImage, err)
	}
	repo, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	// Files the container creates belong to a mapped user ID that the
	// host cannot delete; remove them inside the user namespace before
	// t.TempDir's own cleanup runs.
	t.Cleanup(func() {
		if out, err := exec.Command("podman", "unshare", "rm", "-rf", work).CombinedOutput(); err != nil {
			t.Errorf("podman unshare rm: %v\n%s", err, out)
		}
	})
	// The container runs as its own user, which must be able to write here.
	if err := os.Chmod(work, 0o777); err != nil {
		t.Fatal(err)
	}

	build := exec.Command("go", "build", "-o", filepath.Join(work, "curd.exe"), ".")
	build.Dir = repo
	build.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("cross-compiling curd.exe: %v\n%s", err, out)
	}
	for src, dst := range map[string]string{
		filepath.Join(repo, "curr.bat"):                                   "curr.bat",
		filepath.Join(repo, "execute", "testdata", "curr_bat_checks.bat"): "checks.bat",
	} {
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(work, dst), data, 0o666); err != nil {
			t.Fatal(err)
		}
	}

	cmd := exec.Command("podman", "run", "--rm", "-e", "WINEDEBUG=-all",
		"-v", work+":/work:Z", "-w", "/work", wineImage, "wine", "cmd", "/c", "checks.bat")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "PASS") {
		t.Fatalf("curr.bat checks failed: %v\n%s", err, out)
	}
}
