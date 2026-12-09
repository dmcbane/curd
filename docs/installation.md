---
layout: default
title: Installation Guide - CURD
---

# Installation Guide

[← Back to Home](index.html)

## Prerequisites

CURD requires either:
- Go 1.18 or later (for building from source)
- Or download a pre-built binary

## Installation Methods

### Method 1: Using Go Install (Recommended)

If you have Go installed, this is the easiest method:

```bash
go install github.com/dmcbane/curd/v3@v3.0.0
```

This will install the `curd` binary to `$GOPATH/bin` (usually `~/go/bin`). Make sure this directory is in your PATH.

### Method 2: Download Pre-built Binary

1. Visit the [releases page](https://github.com/dmcbane/curd/releases)
2. Download the appropriate binary for your operating system
3. Extract the binary to a directory in your PATH (e.g., `/usr/local/bin` or `~/bin`)
4. Make it executable (on Unix-like systems):
   ```bash
   chmod +x curd
   ```

### Method 3: Build from Source

Clone the repository and build:

```bash
git clone https://github.com/dmcbane/curd.git
cd curd
./build.sh  # or: go build
```

The binary will be created in the current directory. Move it to a location in your PATH.

## Shell Integration Setup

After installing the `curd` binary, set up the `curr` function, which does the actual `cd`. `curd init <shell>` generates it, together with tab completion of your keywords for `curr`, so one line in your startup file is enough, and the function stays in step with the installed curd.

`curr` always runs `curd get`, so every word after `curr` is a keyword, even one named after a curd command (`curr ls` goes to your `ls` bookmark). It changes directory only when curd succeeds; otherwise curd's message is shown and you stay where you are.

To complete `curd`'s own commands and options as well, also install `curd completions <shell>` where shown. If you prefer to copy a file instead of generating one, the repository has equivalent `curr.sh`, `curr.zsh`, `curr.fish`, `curr.ps1`, `curr.csh` and `curr.bat` wrappers.

### Bash

Add to your `~/.bashrc`:

```bash
eval "$(curd init bash)"

# Optional: also complete curd's commands and options
source <(curd completions bash)
```

Then reload your configuration:
```bash
source ~/.bashrc
```

### Zsh

Add to your `~/.zshrc`, after `autoload -U compinit && compinit` (the `curr` completion needs `compdef`; without it `curr` still works but completes nothing):

```zsh
eval "$(curd init zsh)"

# Optional: also complete curd's commands and options
source <(curd completions zsh)
```

Then reload:
```zsh
source ~/.zshrc
```

### Fish

Add to `~/.config/fish/config.fish`:

```fish
curd init fish | source
```

That defines `curr` and its keyword completion. To complete `curd` itself, install the generated completion script:

```fish
curd completions fish > ~/.config/fish/completions/curd.fish
```

**Name the shell explicitly.** With no argument, `curd completions` reads `$SHELL`, which frequently still names your login shell rather than the fish session you are typing in.

Fish loads a completion file only when you complete the command matching its file name. If you copy `curr.fish` instead of using `curd init`, install the completion script as `curr.fish` too: `ln -sf ~/.config/fish/completions/curd.fish ~/.config/fish/completions/curr.fish`.

Check the result in a new shell without pressing Tab:

```fish
complete -C 'curd '        # commands and saved keywords
complete -C 'curr '        # saved keywords
```

### PowerShell

Add to your PowerShell profile (run `$profile` to find its location):

```powershell
Invoke-Expression (& curd init pwsh | Out-String)
```

If your profile still has the v2 `Set-Alias curr Get-Curd-Directory` line, remove it: an alias takes precedence over the generated `curr` function. Then reload:
```powershell
. $profile
```

### csh/tcsh

`curd init` does not support csh. Add the contents of `curr.csh` to your `~/.cshrc` or `~/.tcshrc`. Since csh has no functions, `curr` is an alias, and the `complete` builtin (a tcsh feature) provides keyword completion:

```csh
alias curr 'set __curd_dir = "`curd get \!*`" && test -n "$__curd_dir" && cd "$__curd_dir"'

# Tab completion for curr: suggest saved keywords (tcsh).
complete curr 'p/1/`curd ls -k`/'
```

### Windows Command Prompt

Create a batch file named `curr.bat` in a directory that's in your PATH (or copy it from the repository):

```batch
@echo off
curd get %* > "%TEMP%\vv.tmp" || exit /b 1
set "VV="
set /p VV=<"%TEMP%\vv.tmp"
if not defined VV exit /b 1
cd /D "%VV%"
```

### Optional: Learn Your Frequent Directories

`curd learn` adds the directories you use most as learned keywords, read from your shell history. For exact tracking, also add the hook for your shell. It records every directory change in a small log that `curd learn` reads. With `curd init`, add `--track` (for example `eval "$(curd init zsh --track)"`). Otherwise add the hook on its own:

```bash
echo 'eval "$(curd hook bash)"' >> ~/.bashrc                    # bash
echo 'eval "$(curd hook zsh)"' >> ~/.zshrc                      # zsh
echo 'curd hook fish | source' >> ~/.config/fish/config.fish    # fish
```

Then run `curd learn` once to turn learning on. After that, learned entries refresh automatically. See the [command reference](commands.html#learn) for details.

## Verify Installation

After installation and shell setup:

1. **Check the curd binary:**
   ```bash
   curd --version
   ```
   Should output: `Curd 3.0.0` (or current version)

2. **Test saving a directory:**
   ```bash
   cd /tmp
   curd save temp
   ```

3. **Test navigation:**
   ```bash
   cd ~
   curr temp  # Should change to /tmp
   ```

## Troubleshooting

### "command not found: curd"

- Ensure the curd binary is in your PATH
- Check installation location: `which curd` or `where curd` (Windows)
- Add the installation directory to PATH if needed

### "command not found: curr"

- Ensure you've added the shell function to your shell configuration
- Reload your shell configuration or start a new terminal session

### Go Build Errors

If you encounter version mismatch errors when building:

```bash
# Use the provided build script
./build.sh

# Or manually unset GOROOT
unset GOROOT && go build
```

### Permission Denied

On Unix-like systems, ensure the binary is executable:
```bash
chmod +x /path/to/curd
```

## Upgrading from v2.x

CURD v3.0.0 adds learned directories. Your `~/.curdrc` is read unchanged. Three things to check:

1. Install from the new module path: `go install github.com/dmcbane/curd/v3@latest`.
2. `learn`, `pin`, `hook`, `get` and `init` are now commands, so bare `curd learn` runs the command. Bookmarks with those names still work through `curd get learn`, and through `curr learn` once your `curr` uses `curd get`.
3. Replace your copied `curr` wrapper with the `curd init` line for your shell (above), or with the updated `curr.*` file. Old wrappers call bare `curd KEYWORD`, so they cannot reach those bookmarks, and they run `cd` even when the lookup fails.

## Upgrading from v1.x

If upgrading from CURD v1.x to v2.0.0:

1. Your config file permissions will be automatically updated to 0600
2. Any paths containing `..` will be rejected and need to be re-saved with absolute paths
3. Back up your config file before upgrading:
   ```bash
   cp ~/.curdrc ~/.curdrc.backup
   ```

## Uninstallation

To uninstall CURD:

1. Remove the binary:
   ```bash
   rm $(which curd)
   ```

2. Remove the shell function from your shell configuration file

3. Optionally, remove the config file:
   ```bash
   rm ~/.curdrc
   ```

---

[← Home](index.html) | [Commands →](commands.html)