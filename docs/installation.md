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

After installing the `curd` binary, you need to set up shell integration to use the `curr` command for directory navigation.

Each `curr.*` script in the repository is self-contained: it defines the `curr` wrapper **and** registers tab completion of your saved keywords (from `curd ls -k`) for `curr`. The snippets below mirror those scripts. To complete `curd`'s own commands and options as well, also source `curd completions <shell>` where shown.

### Bash

Add to your `~/.bashrc`:

```bash
function curr() {
  D=$(curd "$@")
  cd "${D}"
}

# Tab completion for curr: suggest saved keywords (bash only).
if [ -n "$BASH_VERSION" ]; then
  _curr_complete() {
    COMPREPLY=()
    if [ "$COMP_CWORD" -eq 1 ]; then
      local cur=${COMP_WORDS[COMP_CWORD]}
      COMPREPLY=($(compgen -W "$(curd ls -k)" -- "$cur"))
    fi
    return 0
  }
  complete -F _curr_complete curr
fi

# Optional: also complete curd's commands and options
source <(curd completions bash)
```

Then reload your configuration:
```bash
source ~/.bashrc
```

### Zsh

Add to your `~/.zshrc` (make sure `autoload -U compinit && compinit` runs earlier in the file so `compdef` is available):

```zsh
function curr() {
  local D
  D=$(curd "$@")
  cd "${D}"
}

# Tab completion for curr: suggest saved keywords.
_curr_complete() {
  local -a keywords
  keywords=(${(z)"$(curd ls -k)"})
  compadd -a keywords
}
compdef _curr_complete curr

# Optional: also complete curd's commands and options
source <(curd completions zsh)
```

Then reload:
```zsh
source ~/.zshrc
```

### Fish

Create `~/.config/fish/functions/curr.fish`:

```fish
function curr
    set -l D (curd $argv)
    cd "$D"
end

# Tab completion for curr: suggest saved keywords.
complete -c curr -f -a '(curd ls -k | string split -n " ")'
```

The `complete` line above covers `curr` only. To complete `curd` itself, install
the generated completion script under both command names:

```fish
curd completions fish > ~/.config/fish/completions/curd.fish
ln -sf ~/.config/fish/completions/curd.fish ~/.config/fish/completions/curr.fish
```

Two details are easy to trip over:

- **Name the shell explicitly.** With no argument, `curd completions` reads
  `$SHELL`, which frequently still names your login shell rather than the fish
  session you are typing in.
- **Install under both names.** Fish loads a completion file only when you
  complete the command matching its file name, and only for commands that
  exist, so `curd.fish` alone leaves `curr` uncovered.

Check the result in a new shell without pressing Tab:

```fish
complete -C 'curd '        # commands and saved keywords
complete -C 'curr '        # saved keywords
```

### PowerShell

Add to your PowerShell profile (run `$profile` to find its location):

```powershell
Function Get-Curd-Directory {
  [CmdletBinding()]
  Param($arg)
  $content = if ($arg) {curd $arg} Else {curd}
  Set-Location "$content"
}
Set-Alias curr Get-Curd-Directory -Description "Change to a curd directory"

# Tab completion for curr: suggest saved keywords.
Register-ArgumentCompleter -CommandName Get-Curd-Directory -ParameterName arg -ScriptBlock {
    param($commandName, $parameterName, $wordToComplete, $commandAst, $fakeBoundParameters)
    (curd ls -k) -split '\s+' |
        Where-Object { $_ -and $_ -like "$wordToComplete*" } |
        ForEach-Object {
            [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
        }
}
```

Then reload:
```powershell
. $profile
```

### csh/tcsh

Add to your `~/.cshrc` or `~/.tcshrc`. Since csh has no functions, `curr` is an alias, and the `complete` builtin (a tcsh feature) provides keyword completion:

```csh
alias curr 'cd "`curd \!*`"'

# Tab completion for curr: suggest saved keywords (tcsh).
complete curr 'p/1/`curd ls -k`/'
```

### Windows Command Prompt

Create a batch file named `curr.bat` in a directory that's in your PATH:

```batch
@echo off
curd %* > %TEMP%\vv.tmp
set /p VV=<%TEMP%\vv.tmp
cd /D "%VV%"
```

### Optional: Learn Your Frequent Directories

`curd learn` adds the directories you use most as learned keywords, read from your shell history. For exact tracking, also add the hook for your shell. It records every directory change in a small log that `curd learn` reads:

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

CURD v3.0.0 adds learned directories. Your `~/.curdrc` is read unchanged. Two things to check:

1. Install from the new module path: `go install github.com/dmcbane/curd/v3@latest`.
2. `learn`, `pin` and `hook` are now commands. If you saved a bookmark with one of those names, it can no longer be reached as `curr learn` and so on. Re-save it under another name.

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