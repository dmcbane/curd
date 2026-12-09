# CURD

CURD allows you to have quick access to directories that you visit often without having to type the entire path.  If you've used tools like [autojump](https://github.com/wting/autojump), [fasd](https://github.com/clvv/fasd), or [z](https://github.com/rupa/z), then you get the idea.  It is the latest evolution of a script that I have used for years to jump from project directory to project directory.  I decided to rewrite it in [Go](https://golang.org/) as a learning exercise and to simplify the script so that it is easy to maintain across multiple operating systems.  The result is a tool that is easy to integrate into the Windows command prompt, Windows Powershell, Mac Terminal, or Linux/Unix sh/bash/zsh shells.

The name CURD?  It is one character off from curr which is the name of the original script that I used to change the current directory to one that I had previously saved.  The acronym (for ***C**hange to one of a **U**ser's **R**ecurrent **D**irectories*) is completely contrived to match.

## Installation

CURD is written in [Go](https://golang.org/) so you'll need to have it installed to build it.  Once [Go is installed](https://golang.org/doc/install) and GOROOT is added to your path, the following command will install CURD.

    go install github.com/dmcbane/curd/v3@v3.0.0

## Integration

A program can't change its parent shell's directory, so CURD prints the path and a small shell function, `curr`, does the `cd`. Let CURD generate it; add one line to your shell startup file:

```bash
eval "$(curd init bash)"     # ~/.bashrc
eval "$(curd init zsh)"      # ~/.zshrc, after compinit
curd init fish | source      # ~/.config/fish/config.fish
```

For PowerShell, add `Invoke-Expression (& curd init pwsh | Out-String)` to your `$PROFILE`. Add `--track` (for example `eval "$(curd init zsh --track)"`) to include the [directory-tracking hook](#learning-your-frequent-directories) as well.

This defines `curr` with tab completion of your keywords. `curr` always runs `curd get`, which treats its argument as a keyword, so a bookmark named after a curd command still works: `curr ls` goes to your `ls` bookmark, while `curd ls` lists them. `curr` only changes directory when curd succeeds; otherwise curd's message is shown and the directory stays put. Because the script is generated, it stays in step with the installed curd.

**Shells `curd init` doesn't cover.** These use a ready-made wrapper instead:

- **Windows Command Prompt:** copy [curr.bat](https://raw.githubusercontent.com/dmcbane/curd/main/curr.bat) into a folder on your `PATH`. cmd.exe cannot evaluate generated code.
- **Plain POSIX sh** (dash, ksh): add [curr.sh](https://raw.githubusercontent.com/dmcbane/curd/main/curr.sh) to your `.profile`. Unlike `curd init bash`, it only registers tab completion when running under bash.
- **csh/tcsh:** add [curr.csh](https://raw.githubusercontent.com/dmcbane/curd/main/curr.csh) to your `.cshrc` or `.tcshrc`. csh has no functions, so `curr` is an alias, and tcsh's `complete` builtin provides keyword completion.

**Upgrading from v2.x?** Older copies of these wrappers call bare `curd KEYWORD`. They keep working, except for keywords named after a command (`learn`, `pin`, `hook`, `init`, `get`, ...). Replace them with `curd init` (or the new `curr.sh`, `curr.csh` or `curr.bat`) to get `curd get` and the safer error handling. In PowerShell, remove the old `Set-Alias curr Get-Curd-Directory` line first: an alias takes precedence over the generated `curr` function.


### Shell Completion

CURD can generate completion scripts for bash, fish, zsh and PowerShell with the `completions` command. If you omit the shell, CURD detects it from the `SHELL` environment variable.

**Bash:** source the generated script from your `~/.bashrc`:

```bash
curd completions bash > ~/.curd_completion.bash
echo 'source ~/.curd_completion.bash' >> ~/.bashrc
```

**Zsh:** drop the script onto your `$fpath` (or source it from `~/.zshrc`):

```zsh
curd completions zsh > ~/.zsh/completions/_curd
```

**Fish:** write the script into fish's completions directory under *both* command names. Fish loads a completion file only when you complete the command matching its file name, so a lone `curd.fish` never supplies `curr`'s completions:

```fish
curd completions fish > ~/.config/fish/completions/curd.fish
ln -sf ~/.config/fish/completions/curd.fish ~/.config/fish/completions/curr.fish
```

**PowerShell:** add this to your profile after the `curd init pwsh` line, which already completes `curr`:

```powershell
Invoke-Expression (& curd completions pwsh | Out-String)
```

Name the shell explicitly. `curd completions` with no argument detects the shell from `$SHELL`, which often still names your login shell rather than the fish session you are typing in — and would then write a bash or zsh script into fish's completions directory.

Verify without pressing Tab:

```fish
complete -C 'curd '        # commands and saved keywords
complete -C 'curd ls -'    # -k, --keywords-only, ...
```

Both `curd` and `curr` get command, option, and keyword completion.

## Learning Your Frequent Directories

CURD can find the directories you use most and add them as **learned** keywords, without you saving anything:

```bash
curd learn             # read shell history, keep the top 10
curd learn --top 20    # keep 20 (saved as the new default)
curd learn --dry-run   # show the ranking without changing anything
```

`curd learn` reads bash, zsh, fish and PowerShell history. Learned keywords work with `curr` and tab completion just like saved ones, show up in `curd ls` marked `(learned)`, and refresh themselves once a day. Your saved bookmarks always win a keyword clash and are never modified: learned entries live in a separate file, `~/.curdrc.learned`.

- `curd pin KEYWORD` keeps a learned keyword permanently by moving it into `~/.curdrc`.
- `curd rm KEYWORD` removes a learned keyword and stops that directory from being learned again.

**More accurate tracking.** Shell history records commands, not where they ran, so a relative `cd src` is a guess. A small hook records every directory change exactly, including `pushd`, `popd` and zsh's `AUTO_CD`. If you use `curd init`, just add `--track`. Otherwise add the hook on its own:

```bash
eval "$(curd hook bash)"    # in ~/.bashrc
eval "$(curd hook zsh)"     # in ~/.zshrc
curd hook fish | source     # in ~/.config/fish/config.fish
```

For PowerShell, add `Invoke-Expression (& curd hook pwsh | Out-String)` to your `$PROFILE`. The hook appends to `~/.local/state/curd/visits` (override with `CURD_VISITS`) using shell built-ins, so it costs no extra process per directory change. Fish is the exception: it has no built-in clock, so it runs `date`. Set `CURD_NO_TRACK=1` to pause it. Only directory paths are ever stored, never commands.

The settings live at the top of `~/.curdrc.learned`:

```yaml
settings:
  top: 10            # how many directories to learn
  max_age: 24h       # refresh learned entries when older than this
  sources: [auto]    # or a list of history files, e.g. [zsh:~/.zsh_history]
  exclude: [/tmp, /proc, /sys, /dev, /run, /var/tmp]
```

## How It Works

Curd allows you to save the current working directory or a specified path by keyword or to the default keyword. You can later retrieve the path by the same keyword or using the default.  (The default is indicated by not specifying a keyword.) Since changing the directory from within an application doesn't persist once the application exits, Curd can't directly change the current working directory.  To get around this, Curd just prints the directory to STDOUT so that we can use it to change the directory i.e.

     cd $(curd)

will change to the default path or

     cd $(curd go)

will change to the path stored by keyword go.  That is way too much typing for normal use, so the integrations mentioned above reduce it to the following:

     curr
or

     curr go

## Usage

My typical workflow starts with setting up the saved paths in CURD:

    cd ~/src/DMS
    curd save dms
    cd ~/GoogleDrive/dev/rust/projects/testing
    curd save rust --dir=~/GoogleDrive/dev/rust/projects
    curd save test
    cd ~/go/src/github.com/dmcbane/curd
    curd save
    curd save curd

Once the paths are saved, it's easy to bounce around from project to project:

    curr dms
    <work in dms project folder>
    curr
    <work in curd project folder>
    curr test
    <work work in test project folder>

You can use the list command to see what paths are defined:

    curd list

or the clean command to remove non existant paths that are defined:

    curd clean

Typing `curd --help` will display the help screen for CURD which lists all available commands.

```
CURD - Change to one of a User's Recurrent Directories 3.0.0
H. Dale McBane<h.dale.mcbane@gmail.com>
Save and return to paths you visit often.

Usage:
    curd clean [--config <file>] [--verbose]
    curd (completion | comp) CMDLINE ...
    curd completions [<shell>]
    curd get [KEYWORD] [--config <file>] [--verbose]
    curd hook [<shell>]
    curd init [<shell>] [--track]
    curd learn [--top <n>] [--history <file>]... [--dry-run] [--config <file>] [--verbose]
    curd (ls | list) [-k | --keywords-only] [--config <file>] [--verbose]
    curd pin KEYWORD [--config <file>] [--verbose]
    curd (rm | remove) [KEYWORD] [--config <file>] [--verbose]
    curd save [KEYWORD] [--dir <directory>] [--config <file>] [--verbose]
    curd (help | -h | --help)
    curd (version | -V | --version)
    curd [KEYWORD] [--config <file>] [--verbose]

Options:
    --config=<file>  Specify configuration filename [default: /home/user/.curdrc].
    --dir=<directory>  Specify path name to associate with keyword [default: <current directory>].
    -k, --keywords-only  Don't include the path names in the list command.
    --top=<n>  Number of directories to learn; also saved as the new default.
    --history=<file>  History file to learn from instead of the configured
                   sources. Repeatable. Prefix with bash:, zsh:, fish:, pwsh:
                   or visits: to set the format explicitly.
    --dry-run  Show what learn would do without changing anything.
    --track  Include the directory-tracking hook in the init script.
    -h, --help     Show this screen.
    -V, --version  Show version.
    -v, --verbose  Display extra information.

Examples:
    List all of the keywords and paths defined in the default configuration file.
        curd ls

    List all of the keywords defined in the default configuration file.
        curd ls -k

    List all of the paths in a specified configuration file.
        curd list --config some_configuration_file

    Clean paths from the default configuration that do not exist in the
    filesystem.
        curd clean

    Read the default path from the default configuration file.
        curd

    Read a keyword's path. Unlike bare 'curd KEYWORD', get always treats its
    argument as a keyword, even one named after a command such as ls.
        curd get ls

    Save the current directory as the default path in the default configuration
    file.
        curd save

    Save the specified directory as the specified path in the default
    configuration file.
        curd save curd --dir=~/go/src/github.com/dmcbane/curd

    Remove the specified path from the default configuration file. Removing
    a learned keyword also stops it from being learned again.
        curd remove essay

    Learn the directories you use most from shell history and the visits
    log. Learned keywords work like saved ones and refresh automatically.
        curd learn --top 15
        curd learn --dry-run

    Keep a learned keyword permanently by moving it into the configuration.
        curd pin api

    Set up the curr function and its keyword completion, optionally with
    directory tracking. SHELL may be bash, fish, pwsh, or zsh:
        eval "$(curd init zsh --track)"   (~/.zshrc; bash: ~/.bashrc)
        curd init fish --track | source   (~/.config/fish/config.fish)

    Record every directory change for more accurate learning. SHELL may be
    bash, fish, pwsh, or zsh. Add the matching line to your shell startup:
        eval "$(curd hook bash)"        (~/.bashrc; zsh: ~/.zshrc)
        curd hook fish | source         (~/.config/fish/config.fish)

    Internal: print the suggestions for a partial command line. The scripts
    from 'curd completions' (plural) call this; you don't need to run it.
        curd completion curd ls -

    Generate a shell completion script. SHELL may be bash, fish, pwsh or zsh;
    if omitted, the shell is detected from the SHELL environment variable.
        curd completions bash > ~/.curd_completion.bash
```


