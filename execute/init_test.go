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

// curr.sh is for plain POSIX sh, which curd init does not target; it must
// behave like the generated scripts.
func TestStaticCurrFiles(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skipf("bash not installed, skipping integration test: %v", err)
	}
	repo, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	root, env := stubFixture(t)
	body := "source '" + filepath.Join(repo, "curr.sh") + "'" + posixCurrChecks
	runInitShell(t, root, env, "bash", "--norc", "--noprofile", "-c", body)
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

// hostileCurd prints keywords that a shell would execute or glob if the
// completion code evaluated curd's output instead of matching it as text.
const hostileCurd = `#!/bin/sh
case "$1" in
  ls|completion) printf '%s\n' 'safe  $(touch${IFS}PWNED)  ` + "`touch${IFS}PWNED2`" + `  x*' ;;
  *) echo "hostile stub: unexpected $*" >&2; exit 2 ;;
esac
`

// TestBashCompletionNeverEvaluatesKeywords runs every bash completion
// function curd ships against hostileCurd. None may run the embedded
// commands or expand the glob, and each must still offer the words that
// match what was typed.
func TestBashCompletionNeverEvaluatesKeywords(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skipf("bash not installed, skipping integration test: %v", err)
	}
	repo, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	completions := captureStdout(t, func() {
		if err := execute.GenerateCompletions("bash"); err != nil {
			t.Fatal(err)
		}
	})
	cases := []struct{ name, script, fn, cmd string }{
		{"init bash", initScript(t, "bash", false), "_curd_curr_complete", "curr"},
		{"curr.sh", "", "_curr_complete", "curr"},
		{"completions curd", completions, "_completions_curd", "curd"},
		{"completions curr", completions, "_completions_curr", "curr"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			bin := filepath.Join(root, "bin")
			if err := os.MkdirAll(bin, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(bin, "curd"), []byte(hostileCurd), 0o755); err != nil {
				t.Fatal(err)
			}
			// A file that x* would glob to if the output were expanded.
			if err := os.WriteFile(filepath.Join(root, "xfile"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
			script := filepath.Join(repo, "curr.sh")
			if c.script != "" {
				script = filepath.Join(root, "script.bash")
				if err := os.WriteFile(script, []byte(c.script), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			body := `source '` + script + `'
check() {
  COMP_WORDS=(` + c.cmd + ` "$1"); COMP_CWORD=1; COMPREPLY=()
  ` + c.fn + `
  local got; got=$(printf '[%s]' "${COMPREPLY[@]}")
  [ "$got" = "$2" ] || { echo "FAIL: completing '$1' gave $got, want $2"; exit 1; }
}
check '' '[safe][$(touch${IFS}PWNED)][` + "`touch${IFS}PWNED2`" + `][x*]'
check 's' '[safe]'
check 'x' '[x*]'
[ -e PWNED ] || [ -e PWNED2 ] && { echo "FAIL: completion executed a keyword"; exit 1; }
exit 0
`
			env := append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			runInitShell(t, root, env, "bash", "--norc", "--noprofile", "-c", body)
		})
	}
}

// debianImage provides dash, the POSIX sh curr.sh is written for. The test
// never pulls it.
const debianImage = "docker.io/library/debian:trixie-20261005-slim"

// TestStaticCurrSh_Dash loads curr.sh in dash: POSIX shells parse a whole
// if-block before running it, so any bash-only syntax outside the eval
// string breaks the file there.
func TestStaticCurrSh_Dash(t *testing.T) {
	if _, err := exec.LookPath("podman"); err != nil {
		t.Skipf("podman not installed, skipping dash test: %v", err)
	}
	if err := exec.Command("podman", "image", "exists", debianImage).Run(); err != nil {
		t.Skipf("%s not pulled, skipping dash test: %v", debianImage, err)
	}
	repo, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	root, _ := stubFixture(t)
	body := ". /curr.sh" + posixCurrChecks
	cmd := exec.Command("podman", "run", "--rm",
		"-v", root+":/t:Z", "-v", filepath.Join(repo, "curr.sh")+":/curr.sh:ro,Z",
		"-w", "/t", "-e", "STUB_ROOT=/t", "-e", "PATH=/t/bin:/usr/bin:/bin",
		debianImage, "dash", "-c", body)
	out, err := cmd.CombinedOutput()
	if err != nil || len(out) > 0 {
		t.Fatalf("curr.sh under dash: %v\n%s", err, out)
	}
}

// TestBashCompletion_RealCurd runs the generated bash completion against a
// curd built from this tree, so the text matching stays in step with what
// curd completion actually prints.
func TestBashCompletion_RealCurd(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skipf("bash not installed, skipping integration test: %v", err)
	}
	repo, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	build := exec.Command("go", "build", "-o", filepath.Join(bin, "curd"), ".")
	build.Dir = repo
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building curd: %v\n%s", err, out)
	}
	home := filepath.Join(root, "home")
	for _, d := range []string{home, filepath.Join(root, "proj"), filepath.Join(root, "pdir")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(home, ".curdrc"), []byte("proj: "+filepath.Join(root, "proj")+"\nplay: /p\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "completion.bash")
	if err := os.WriteFile(script, []byte(captureStdout(t, func() {
		if err := execute.GenerateCompletions("bash"); err != nil {
			t.Fatal(err)
		}
	})), 0o644); err != nil {
		t.Fatal(err)
	}
	body := `source '` + script + `'
check() { # fn want words...
  local fn=$1 want=$2; shift 2
  COMP_WORDS=("$@"); COMP_CWORD=$(( $# - 1 )); COMPREPLY=()
  $fn
  local got; got=$(printf '[%s]' "${COMPREPLY[@]}")
  [ "$got" = "$want" ] || { echo "FAIL: $fn on '$*' gave $got, want $want"; exit 1; }
}
check _completions_curd '[pin][play][proj]' curd p
check _completions_curd '[-h][--help][-V][--version][--config][-v][--verbose][-k][--keywords-only]' curd ls -
check _completions_curd '[pdir]' curd save --dir pd
check _completions_curr '[play][proj]' curr p
exit 0
`
	env := append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "HOME="+home, "XDG_STATE_HOME="+filepath.Join(root, "state"))
	runInitShell(t, root, env, "bash", "--norc", "--noprofile", "-c", body)
}

// TestGenerateCompletions_PwshIntegration loads `curd completions pwsh` into
// real PowerShell and completes against a curd built from this tree, with the
// same cases as TestBashCompletion_RealCurd.
func TestGenerateCompletions_PwshIntegration(t *testing.T) {
	pwshOrSkip(t)
	repo, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	build := exec.Command("go", "build", "-o", filepath.Join(bin, "curd"), ".")
	build.Dir = repo
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building curd: %v\n%s", err, out)
	}
	home := filepath.Join(root, "home")
	for _, d := range []string{home, filepath.Join(root, "proj"), filepath.Join(root, "pdir")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(home, ".curdrc"), []byte("proj: "+filepath.Join(root, "proj")+"\nplay: /p\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "completion.ps1")
	if err := os.WriteFile(script, []byte(captureStdout(t, func() {
		if err := execute.GenerateCompletions("pwsh"); err != nil {
			t.Fatal(err)
		}
	})), 0o644); err != nil {
		t.Fatal(err)
	}
	// A profile defines curr with curd init and then adds these completions.
	initPs1 := filepath.Join(root, "init.ps1")
	if err := os.WriteFile(initPs1, []byte(captureStdout(t, func() {
		if err := execute.GenerateInit("pwsh", false); err != nil {
			t.Fatal(err)
		}
	})), 0o644); err != nil {
		t.Fatal(err)
	}
	checks := filepath.Join(root, "checks.ps1")
	if err := os.WriteFile(checks, []byte(`$ErrorActionPreference = 'Stop'
. '`+initPs1+`'
. '`+script+`'
function Fail($msg) { Write-Output "FAIL: $msg"; exit 1 }
function Complete($line) {
    $c = TabExpansion2 -inputScript $line -cursorColumn $line.Length
    ($c.CompletionMatches | ForEach-Object CompletionText) -join ','
}
$got = Complete 'curd p'
if ($got -ne 'pin,play,proj') { Fail "curd p = [$got]" }
$got = Complete 'curd ls -'
if ($got -ne '-h,--help,-V,--version,--config,-v,--verbose,-k,--keywords-only') { Fail "curd ls - = [$got]" }
$got = Complete 'curd ls --k'
if ($got -ne '--keywords-only') { Fail "curd ls --k = [$got]" }
$got = Complete 'curd save --dir pd'
if ($got -notmatch 'pdir') { Fail "curd save --dir pd fell back to [$got], want path completion" }
$got = Complete 'curr p'
if ($got -ne 'play,proj') { Fail "curr p = [$got]" }
exit 0
`), 0o644); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "HOME="+home, "XDG_STATE_HOME="+filepath.Join(root, "state"))
	runInitShell(t, root, env, "pwsh", "-NoProfile", "-NonInteractive", "-File", checks)
}

// Windows PowerShell 5.1 lacks the PowerShell 6+ $Is* variables.
func TestGenerateCompletions_PwshAvoidsPS6OnlyVariables(t *testing.T) {
	out := captureStdout(t, func() {
		if err := execute.GenerateCompletions("pwsh"); err != nil {
			t.Fatal(err)
		}
	})
	for _, v := range []string{"$IsWindows", "$IsLinux", "$IsMacOS"} {
		if strings.Contains(out, v) {
			t.Errorf("pwsh completion uses %s", v)
		}
	}
}
