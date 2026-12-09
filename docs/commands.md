---
layout: default
title: Command Reference - CURD
---

# Command Reference

[← Back to Home](index.html)

## Overview

CURD provides commands for saving, retrieving, and managing directory bookmarks, and for learning the directories you use most from shell history. All commands are run using the `curd` binary, while navigation uses the `curr` shell function.

## Basic Syntax

```bash
curd [COMMAND] [KEYWORD] [OPTIONS]
curr [KEYWORD]  # For navigation (requires shell integration)
```

## Commands

### save

Save a directory with a keyword for quick access.

**Syntax:**
```bash
curd save [KEYWORD] [--dir <directory>] [--config <file>] [--verbose]
```

**Options:**
- `KEYWORD` - Name to associate with the directory (default: "default"). Letters, digits and `_ . - +` only, not starting with `-`. Keywords are offered by tab completion, which inserts them into your command line, so characters a shell would expand or split are refused. An older keyword that breaks this rule still works with `curd get` and `curr`, but it is left out of `curd ls -k` and completion, and `curd ls` warns about it.
- `--dir <directory>` - Directory to save (default: current directory). It must exist and be a directory, and may not contain a `..` path element (a name such as `my..dir` is fine).
- `--config <file>` - Use alternate config file
- `--verbose` - Report on stderr what the command did (output on stdout is unchanged)

**Examples:**
```bash
# Save current directory as default
curd save

# Save current directory with keyword
cd ~/projects/website
curd save web

# Save specific directory
curd save docs --dir=~/Documents

# Use verbose output
curd save myproject --verbose
```

### list (ls)

List all saved directories and their keywords.

**Syntax:**
```bash
curd list [-k | --keywords-only] [--config <file>] [--verbose]
curd ls   # Alias for list
```

**Options:**
- `-k, --keywords-only` - Show only keywords, not paths
- `--config <file>` - Use alternate config file
- `--verbose` - Report on stderr what the command did (output on stdout is unchanged)

**Examples:**
```bash
# List all saved paths
curd list

# Output (learned entries are marked):
# default - /home/user
# docs - /home/user/Documents
# project - /home/user/projects/current
# api - /home/user/work/api-server (learned)

# List keywords only
curd ls -k

# Output (saved and learned keywords):
# api  docs  project
```

### remove (rm)

Remove a saved directory from the configuration.

**Syntax:**
```bash
curd remove [KEYWORD] [--config <file>] [--verbose]
curd rm [KEYWORD]  # Alias for remove
```

Removing a keyword that is neither saved nor learned is an error, and the configuration is left untouched. Removing a learned keyword also adds its directory to the ignore list in `~/.curdrc.learned`, so `curd learn` will not bring it back.

**Options:**
- `KEYWORD` - Keyword of the path to remove (default: "default")
- `--config <file>` - Use alternate config file
- `--verbose` - Report on stderr what the command did (output on stdout is unchanged)

**Examples:**
```bash
# Remove a specific keyword
curd remove oldproject

# Remove default keyword
curd rm default

# Remove with verbose output
curd remove test --verbose
```

### clean

Remove all saved paths that no longer exist in the filesystem. Learned entries whose directories are gone are removed too. The `default` keyword is never removed.

`clean` lists each entry it removed, marking learned ones, or says there was nothing to clean. A file is rewritten only when something was removed from it.

```
$ curd clean
Removed 2 entries:
  old-proj  /home/me/src/old-proj
  tmpwork   /home/me/tmpwork  (learned)
```

**Syntax:**
```bash
curd clean [--config <file>] [--verbose]
```

**Options:**
- `--config <file>` - Use alternate config file
- `--verbose` - Report on stderr what the command did (output on stdout is unchanged)

**Examples:**
```bash
# Clean up non-existent paths
curd clean
```

### Read (Default Command)

Retrieve the path associated with a keyword. This is the default command when no command is specified.

**Syntax:**
```bash
curd [KEYWORD] [--config <file>] [--verbose]
```

**Options:**
- `KEYWORD` - Keyword to look up (default: "default")
- `--config <file>` - Use alternate config file
- `--verbose` - Report on stderr what the command did (output on stdout is unchanged)

**Examples:**
```bash
# Get default path
curd

# Get specific path
curd project

# Output: /home/user/projects/current
```

### get

Read a keyword's path, like the default command, but always treat the argument as a keyword, even one named after a command. This is what `curr` runs.

**Syntax:**
```bash
curd get [KEYWORD] [--config <file>] [--verbose]
```

```bash
curd get ls      # the path saved as "ls" (curd ls lists bookmarks instead)
curd get         # the default path
```

### learn

Learn the directories you visit most from shell history and keep the top N as learned keywords.

**Syntax:**
```bash
curd learn [--top <n>] [--history <file>]... [--dry-run] [--config <file>] [--verbose]
```

**Options:**
- `--top <n>` - Number of directories to keep (default 10). The value is saved as the new default.
- `--history <file>` - Read this history file instead of the configured sources. Repeat for several files. The format is guessed from the file name; prefix with `bash:`, `zsh:`, `fish:`, `pwsh:` or `visits:` to set it.
- `--dry-run` - Print the ranking without changing anything.
- `--verbose` - Also show how many directory visits each source contributed.

By default, `learn` reads the visits log written by [`curd hook`](#hook), `$HISTFILE`, `~/.zsh_history` (or `$ZDOTDIR/.zsh_history`, `~/.histfile`), `~/.bash_history`, fish's `fish_history` and PowerShell's `ConsoleHost_history.txt`, whichever exist.

How directories are ranked:
- `cd`, `pushd`, `chdir` and `curr` lines count. So do PowerShell's `Set-Location`, `sl` and `Push-Location`.
- Absolute paths and paths starting with `~` or `$HOME` count fully. A relative `cd` is resolved by replaying from the last known directory and counts half, because sessions interleave in one history file.
- Each visit loses half its weight every seven days. History lines without timestamps are aged by their position in the file.
- Your home directory, `/`, directories you already saved, ignored directories, excluded prefixes and directories that no longer exist are skipped.

Keywords come from the directory name (`api-server`). On a clash, the parent's name is added (`work-api-server`), and after that a number (`api-server-2`). A directory keeps its learned keyword across refreshes, and command names such as `ls` or `learn` are never used.

Learned entries refresh automatically during keyword lookups and `curd ls` once they are older than `max_age` (default one day).

**Examples:**
```bash
curd learn --dry-run
# Would learn 3 directories into /home/user/.curdrc.learned:
#   api-server  /home/user/work/api-server  (score 6.20)
#   dotfiles    /home/user/dotfiles         (score 3.10)
#   blog        /home/user/sites/blog       (score 1.75)

curd learn --top 20
curd learn --history ~/.zsh_history --history fish:/mnt/old/fish_history
```

### pin

Move a learned keyword into `~/.curdrc` so it is kept permanently.

**Syntax:**
```bash
curd pin KEYWORD [--config <file>] [--verbose]
```

### hook

Print a shell snippet that records every directory change in the visits log. This gives `learn` exact data, including `pushd`, `popd` and zsh's `AUTO_CD`, which history files do not show.

**Syntax:**
```bash
curd hook [<shell>]
```

`<shell>` is `bash`, `zsh`, `fish` or `pwsh`. When it is omitted, the shell is detected from `$SHELL`.

```bash
eval "$(curd hook bash)"                         # ~/.bashrc
eval "$(curd hook zsh)"                          # ~/.zshrc
curd hook fish | source                          # ~/.config/fish/config.fish
Invoke-Expression (& curd hook pwsh | Out-String)  # PowerShell $PROFILE
```

How each shell is hooked:

| Shell | Hook |
|---|---|
| zsh | `chpwd` |
| fish | `--on-variable PWD` |
| bash | `PROMPT_COMMAND` (chained, never replaced) |
| PowerShell | wraps `prompt` |

Each change appends one `epoch<TAB>directory` line to `$CURD_VISITS`, which defaults to `$XDG_STATE_HOME/curd/visits` or `~/.local/state/curd/visits`. The append uses shell built-ins, so it costs no extra process per directory change. Fish is the exception: it has no built-in clock, so it runs `date`. Set `CURD_NO_TRACK=1` to pause tracking. `curd learn` folds the log into `~/.curdrc.learned` and then deletes it.

### init

Print the `curr` function and its keyword completion for your shell, so `curr` is set up with one line.

**Syntax:**
```bash
curd init [<shell>] [--track]
```

`<shell>` is `bash`, `zsh`, `fish` or `pwsh`; when omitted it is detected from `$SHELL`. `--track` appends the [`hook`](#hook) snippet.

```bash
eval "$(curd init bash --track)"                         # ~/.bashrc
eval "$(curd init zsh --track)"                          # ~/.zshrc, after compinit
curd init fish --track | source                          # ~/.config/fish/config.fish
Invoke-Expression (& curd init pwsh --track | Out-String)  # PowerShell $PROFILE
```

The generated `curr` runs `curd get "$@"` and changes directory only when curd exits successfully and prints a path. Otherwise curd's message is shown, `curr` returns non-zero, and the directory is unchanged. csh/tcsh and cmd.exe are not supported; use `curr.csh` or `curr.bat` from the repository.

### help

Display help information.

**Syntax:**
```bash
curd help
curd --help
curd -h
```

### version

Display version information.

**Syntax:**
```bash
curd version
curd --version
curd -V
```

### completion (comp)

**Internal.** Prints the suggestions for a partial command line. The scripts that [`curd completions`](#completions) (plural) generates call it on every Tab press; you don't need to run it yourself, and tab completion never offers it.

**Syntax:**
```bash
curd completion CMDLINE ...
curd comp CMDLINE ...  # Alias
```

Example: `curd completion curd ls -` prints the options `ls` accepts. The name is kept as it is because completion scripts already installed call it.

### completions

Generate a shell completion script for `curd` and `curr`. This is the command you run when setting up completion; the singular [`completion`](#completion-comp) is the internal helper that script calls.

**Syntax:**
```bash
curd completions [<shell>]
```

**Options:**
- `<shell>` - The shell to generate completion for: `bash`, `fish`, `pwsh` (or `powershell`), or `zsh`. If omitted, the shell is detected from the `SHELL` environment variable.

The script is written to standard output, so redirect or source it as appropriate for your shell.

**Examples:**
```bash
# Bash — source on shell startup
source <(curd completions bash)

# Zsh — install onto the fpath
curd completions zsh > ~/.zsh/completions/_curd

# Fish — install into fish's completions directory under both command names
curd completions fish > ~/.config/fish/completions/curd.fish
ln -sf ~/.config/fish/completions/curd.fish ~/.config/fish/completions/curr.fish

# PowerShell — add to $PROFILE after the curd init pwsh line
Invoke-Expression (& curd completions pwsh | Out-String)

# Auto-detect the current shell from $SHELL
curd completions
```

Fish loads a completion file only when completing the command that matches its
file name, which is why the fish script is installed as both `curd.fish` and
`curr.fish`.

Detection reads `$SHELL`, which names your login shell. If you are typing in a
different shell than the one `$SHELL` records, pass the shell name explicitly.

## Global Options

These options can be used with most commands:

- `--config=<file>` - Use a custom configuration file instead of the default `~/.curdrc`
- `--verbose` or `-v` - Report on stderr what the command did; stdout, which `curr` and completion read, is the same with or without it
- `--help` or `-h` - Show help information
- `--version` or `-V` - Show version information

## Navigation with curr

The `curr` function (set up with [`curd init`](#init) or a `curr.*` file) is used for actual directory navigation. Every argument is a keyword, even one named after a curd command:

```bash
# Navigate to default directory
curr

# Navigate to a saved directory
curr project

# Navigate to a bookmark named after a command
curr ls

# curr is equivalent to:
# cd "$(curd get project)"   (but only if curd succeeds)
```

## Configuration File

By default, CURD stores saved paths in `~/.curdrc` in YAML format:

```yaml
default: /home/user
docs: /home/user/Documents
project: /home/user/projects/current
downloads: /home/user/Downloads
```

The file uses restrictive permissions (0600) for security.

Learned entries are kept separately in `~/.curdrc.learned` (or `<config>.learned` with `--config`), also with 0600 permissions, so `.curdrc` is never rewritten by learning:

```yaml
settings:
  top: 10                # how many directories to learn
  max_age: 24h           # refresh when older than this
  sources: [auto]        # or explicit files, e.g. [zsh:~/.zsh_history]
  exclude: [/tmp, /proc, /sys, /dev, /run, /var/tmp]
refreshed_at: 2026-12-08T09:00:00Z
entries:
  api-server: /home/user/work/api-server
ignored:
  - /home/user/scratch
visits: {}               # decayed scores folded in from the visits log
```

## Exit Codes

- `0` - Success
- `1` - Error (command failed, path not found, etc.)

## Examples Workflow

```bash
# Initial setup
cd ~/projects/backend
curd save be

cd ~/projects/frontend
curd save fe

cd ~/Documents
curd save docs

# Daily usage
curr be    # Jump to backend
curr fe    # Jump to frontend
curr docs  # Jump to documents

# Let CURD learn the rest
curd learn          # Add your most-used directories as learned keywords
curr api-server     # Jump to a learned directory
curd pin api-server # Keep it for good

# Maintenance
curd list           # See all saved and learned paths
curd clean          # Remove non-existent paths
curd remove old     # Remove specific path
```

---

[← Installation](installation.html) | [Home](index.html) | [FAQ →](faq.html)