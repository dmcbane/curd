# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [3.1.1] - 2026-12-08

### Fixed
- Fish completion offered `--dir` after every `curd` command; it now appears only after `save`, the one command that takes it. Regenerate installed scripts with `curd completions fish`.

### Changed
- Install instructions use `go install github.com/dmcbane/curd/v3@latest` instead of a pinned version.

## [3.1.0] - 2026-12-08

### Added
- `curd completions pwsh` (or `powershell`) generates PowerShell completion for `curd`: commands, options and keywords, with path completion after `--config` and `--dir`. Add `Invoke-Expression (& curd completions pwsh | Out-String)` to your profile after the `curd init pwsh` line. `TestGenerateCompletions_PwshIntegration` runs it in real PowerShell.

### Changed
- `--verbose` reports what each command did, on stderr: the path a keyword resolved to and which file it came from, what `save`, `rm` and `pin` wrote, how many entries `ls` and `clean` looked at, and (as before) what each history file gave `learn`. Stdout is the same with or without it. `learn`'s per-source lines moved from stdout to stderr.
- Help text and the command reference mark `curd completion` as the internal helper that the scripts from `curd completions` call, so the two are easier to tell apart. The name is unchanged because installed completion scripts depend on it.
- `curd clean` lists the entries it removed, marking learned ones, or prints `Nothing to clean`. Before, it printed nothing and rewrote `.curdrc` and the learned file even when nothing changed; now each file is written only when something was removed from it.
- The `curd completions` scripts for bash, zsh and fish run `command curd`, as the `curd init` scripts do, so a shell function or alias named `curd` can't intercept completion.

### Removed
- The dump of parsed arguments that `--verbose` printed.

## [3.0.0] - 2026-12-08

### Added
- `curd learn [--top N] [--history FILE]... [--dry-run]` learns the directories you visit most and adds the top N (default 10) as **learned** keywords. It reads bash (including `#timestamp` lines), zsh (plain and extended history), fish and PowerShell (PSReadLine) history, found automatically from `HOME`, `HISTFILE`, `ZDOTDIR` and the XDG directories, or given with `--history` (prefix `bash:`, `zsh:`, `fish:`, `pwsh:` or `visits:` to force a format). Absolute `cd`/`pushd`/`curr` targets count fully; relative `cd`s are replayed from the last known directory at half weight. Scores decay with a seven-day half-life. `--top` is saved as the new default. Only directory paths are stored, never command text.
- `curd hook [<shell>]` prints a directory-tracking snippet for bash, zsh, fish or PowerShell (`eval "$(curd hook zsh)"`, `curd hook fish | source`). It appends each directory change to a visits log (`$XDG_STATE_HOME/curd/visits` by default, or `$CURD_VISITS`) using shell built-ins, catching `pushd`, `popd` and `AUTO_CD` that history misses. Set `CURD_NO_TRACK=1` to pause it. `learn` folds the log into stored scores and deletes it, so it never grows unbounded.
- `curd pin KEYWORD` moves a learned entry into `.curdrc` permanently.
- `curd get [KEYWORD]` reads a keyword's path, always treating its argument as a keyword, even one named after a curd command (`curd get ls`).
- `curd init [<shell>] [--track]` prints the `curr` function and its keyword completion for bash, zsh, fish or PowerShell (`eval "$(curd init zsh)"`, `curd init fish | source`); `--track` appends the `curd hook` snippet. The generated `curr` runs `curd get`, so every keyword works through `curr`, including `curr ls` and `curr learn`, and it changes directory only when curd succeeds and prints a path. Otherwise curd's message is shown, the exit status is non-zero and the directory is unchanged.
- Learned entries are stored in `<config>.learned` (`~/.curdrc.learned`, mode 0600) with their settings (`top`, `max_age`, `sources`, `exclude`), an ignore list and visit scores. `.curdrc` keeps its format and is never rewritten by learning. Learning stays off until you run `curd learn` once.
- Learned entries refresh automatically when older than `max_age` (default `24h`) during keyword lookups and `curd ls`, but never during `curd ls -k` or completion. A failed refresh keeps the previous entries and prints a warning on stderr; stdout stays a clean path for `curr`.

### Changed
- **BREAKING**: The module path is now `github.com/dmcbane/curd/v3`. Install with `go install github.com/dmcbane/curd/v3@latest`.
- **BREAKING**: `learn`, `pin`, `hook`, `get` and `init` are now commands, so bare `curd learn` and so on run the command instead of reading a bookmark with that name. Use `curd get learn`; `curr learn` works too with the new wrappers. Bare `curd get` now reads the default keyword rather than a bookmark named `get`.
- **BREAKING**: `curr.zsh`, `curr.fish` and `curr.ps1` are removed; use `curd init zsh`, `curd init fish` or `curd init pwsh`, which generate the same function and stay in step with the installed curd. The PowerShell file's v2 layout (`Set-Alias curr Get-Curd-Directory`) also blocked the generated `curr` function. Copies already in your shell configuration keep working.
- The remaining `curr.sh` (plain POSIX sh), `curr.csh` and `curr.bat` wrappers, for shells `curd init` doesn't cover, call `curd get`, and no longer `cd` when curd fails or prints nothing. Previously a failed lookup ran `cd` with an empty argument. `curr.sh` and `curr.csh` are tested in real bash and tcsh, and `curr.bat` in cmd.exe under Wine (`TestStaticCurrBat`, which runs when podman and the `scottyhardy/docker-wine` image are present).
- **BREAKING** (Go API): `args.NewArgs` now returns `(*Args, error)`, with `args.ErrExit` signalling that help or version was printed. `config.Config` gains a `Learned` field.
- Keyword lookup, `curd ls -k` and shell completion include learned keywords. Saved bookmarks always win a keyword clash. `curd ls` marks learned entries with `(learned)`.
- `curd rm` on a learned keyword removes it and adds its directory to the ignore list so it is not learned again. `curd clean` also drops learned entries whose directories no longer exist.
- Error messages quote the keyword they name (`"proj" does not exist in …`), as invalid-keyword errors already did.
- `curd init`, `curd hook` and `curd completions` share one shell lookup. All three accept `powershell` for `pwsh` where they support it, and word their errors the same way (`unsupported shell "tcsh" for completions: supported shells are bash, fish, zsh`).
- Tab completion offers the `completions` command.
- **Go API**: `execute.ExecuteCommand` returns an error for `init`, `hook` and `completions`, which `main` sends straight to `GenerateInit`, `GenerateHook` and `GenerateCompletions`.

### Security
- Bash tab completion no longer evaluates keywords. The completion functions (from `curd completions bash`, `curd init bash` and `curr.sh`) passed curd's output to `compgen -W`, which runs `$(...)` and expands globs inside each word, so a keyword such as `$(touch${IFS}x)` in `.curdrc` ran its command on every Tab. They now match the words as plain text.
- `curd save` refuses keywords other than letters, digits and `_ . - +` (not starting with `-`). Existing unsafe keywords still resolve, but `curd ls -k` and completion leave them out, and `curd ls` warns about them on stderr.
- The `curd hook` snippets create the visits log directory with mode 700, so other local users cannot read the directories you visit. An existing directory is left as it is.
- `.curdrc` is set to mode 0600 on every save, not only when curd creates it.

### Fixed
- `--verbose` printed its dump of the parsed arguments to stdout, so `curr KEYWORD --verbose` tried to `cd` into the dump. It now goes to stderr.
- `curd rm` of a keyword that is neither saved nor learned reported success and rewrote `.curdrc`. It now fails with the same message as `curd get` and leaves the file alone.
- `curd save --dir` accepted a file, which `curr` then could not enter. It now requires a directory.
- `curd save --dir` refused any path containing `..`, such as `my..dir`. Only a `..` path element is refused now.
- `curd completions` exited 0 when writing the script failed. It now reports the error, as `curd init` and `curd hook` do.
- `curr.sh` loads in POSIX shells such as dash. Its bash-only completion code is now kept in an `eval` string; before, dash rejected the whole file with a syntax error (since 2.2.0).

## [2.2.1] - 2026-08-18

### Fixed
- Fish completion for `curd` itself. The generated fish script now completes file paths after `--config` and directories after `--dir` instead of offering nothing, and splits `curd ls -k` output with `string split -n` so empty elements are discarded.

### Changed
- The generated fish script carries an install header explaining that fish loads a completion file only when completing the command matching its file name, so it must be installed as both `curd.fish` and `curr.fish`. README, installation guide, and command reference document the two-name install, the `$SHELL` detection caveat, and how to verify with `complete -C`.

### Added
- `TestGenerateCompletions_FishIntegration` runs the generated script under a real fish shell in a throwaway `XDG_CONFIG_HOME` and asserts on `complete -C` output. Skipped when fish is not installed.

## [2.2.0] - 2026-06-26

### Added
- Tab completion of saved keywords for the `curr` wrapper, built directly into the example integration scripts. Sourcing `curr.sh` (bash), `curr.fish`, or `curr.ps1` (PowerShell) now both defines `curr` and registers keyword completion using `curd ls -k` as the source.
- New example integration scripts `curr.zsh` (zsh `compdef` completion) and `curr.csh` (csh/tcsh alias with `complete` builtin), giving every supported shell a self-contained `curr` wrapper with keyword completion.

### Changed
- Documentation (README, installation guide, and overview) updated to show the self-contained `curr` snippets with completion for bash, zsh, fish, PowerShell, and csh/tcsh.

## [2.1.0] - 2026-06-14

### Added
- `curd completions [<shell>]` command that generates a shell completion script for `bash`, `fish`, or `zsh`. When the shell argument is omitted it is detected from the `SHELL` environment variable. The generated scripts wire up completion for both `curd` and `curr` using the existing `curd completion` dynamic helper.

### Removed
- The static `curd_completion.bash` file. Bash completion is now produced on demand with `curd completions bash`, which keeps a single source of truth and adds fish/zsh support.

## [2.0.1] - 2026-06-14

### Fixed
- Bumped reported version to 2.0.1 to match the published release tag
- Republished the module so the Go proxy serves the corrected `/v2` content (including the CHANGELOG `/v2` migration note)

## [2.0.0] - 2024-06-14

### Changed (Breaking)
- **BREAKING**: Module path changed to `github.com/dmcbane/curd/v2` as required by Go for v2+ modules. Install with `go install github.com/dmcbane/curd/v2@latest` and import internal packages from the `/v2` path
- **BREAKING**: Config file permissions changed from 0644 to 0600 for improved security (user-only access)
- **BREAKING**: Path validation now rejects directory traversal attempts (paths containing "..")

### Added
- Path traversal protection to prevent security vulnerabilities
- Warning message when HOME/USERPROFILE environment variables are not set
- Fallback to current directory when home directory is undefined
- Security-focused test suite
- Build and test shell scripts to handle Go environment conflicts
- Improved error messages with context

### Fixed
- Error handling for `filepath.Abs` that was previously ignored
- List command edge case when no keys are defined
- Inefficient error creation pattern (replaced `errors.New(fmt.Sprintf())` with `fmt.Errorf()`)
- Non-idiomatic error handling in `config.NewConfig`
- Go module version format (was 1.22.2, now 1.18)
- Code formatting issues identified by gofmt
- Naming convention (default_config to defaultConfig)
- Unnecessary parentheses in map access

### Improved
- Refactored BashCompletionHelper function for better maintainability
- Extracted helper functions to reduce code complexity
- Better separation of concerns in completion logic

## [1.2.4] - 2019-10-14
- Previous version (see git history for details)