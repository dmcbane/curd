# CURD

CURD allows you to have quick access to directories that you visit often without having to type the entire path.  If you've used tools like [autojump](https://github.com/wting/autojump), [fasd](https://github.com/clvv/fasd), or [z](https://github.com/rupa/z), then you get the idea.  It is the latest evolution of a script that I have used for years to jump from project directory to project directory.  I decided to rewrite it in [Go](https://golang.org/) as a learning exercise and to simplify the script so that it is easy to maintain across multiple operating systems.  The result is a tool that is easy to integrate into the Windows command prompt, Windows Powershell, Mac Terminal, or Linux/Unix sh/bash/zsh shells.

The name CURD?  It is one character off from curr which is the name of the original script that I used to change the current directory to one that I had previously saved.  The acronym (for ***C**hange to one of a **U**ser's **R**ecurrent **D**irectories*) is completely contrived to match.

## Installation

CURD is written in [Go](https://golang.org/) so you'll need to have it installed to build it.  Once [Go is installed](https://golang.org/doc/install) and GOROOT is added to your path, the following command will install CURD.

    go install github.com/dmcbane/curd/v3@v3.0.0

## Integration

To actually make CURD useful, it needs to be integrated into the terminal/command shell of your choice:

**Windows Command Prompt:** Copy [curr.bat](https://raw.githubusercontent.com/dmcbane/curd/master/curr.bat) into a folder in your path.

    @echo off
    curd %* > %TEMP%\vv.tmp
    set /p VV=<%TEMP%\vv.tmp
    cd /D "%VV%"

**Windows Powershell:** Add the contents of [curr.ps1](https://raw.githubusercontent.com/dmcbane/curd/master/curr.ps1) into your $profile.  This will create a function that will change to the directory specified by CURD and register tab completion of saved keywords for `curr`.

    Function Get-Curd-Directory {
      [CmdletBinding()]
        Param($arg)
          $content = if ($arg) {curd $arg} Else {curd}
          Set-Location "$content"
    };Set-Alias curr Get-Curd-Directory -Description "Change the current directory to the selected curd directory."

    Register-ArgumentCompleter -CommandName Get-Curd-Directory -ParameterName arg -ScriptBlock {
        param($commandName, $parameterName, $wordToComplete, $commandAst, $fakeBoundParameters)
        (curd ls -k) -split '\s+' |
            Where-Object { $_ -and $_ -like "$wordToComplete*" } |
            ForEach-Object {
                [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
            }
    }

**Mac/Unix/Linux sh or bash:** Add the contents of [curr.sh](https://raw.githubusercontent.com/dmcbane/curd/master/curr.sh) into your .profile or .bashrc to create a function that will change to the directory specified by CURD.  Under bash it also registers tab completion of saved keywords for `curr`.

    function curr() {
      D=$(curd "$@")
      cd "${D}"
    }

    # Tab completion for curr (bash only).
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

**Zsh:** Add the contents of [curr.zsh](https://raw.githubusercontent.com/dmcbane/curd/master/curr.zsh) into your .zshrc.  It defines `curr` and registers keyword completion through zsh's `compdef` system (ensure `autoload -U compinit && compinit` runs earlier in your .zshrc).

    function curr() {
      local D
      D=$(curd "$@")
      cd "${D}"
    }

    _curr_complete() {
      local -a keywords
      keywords=(${(z)"$(curd ls -k)"})
      compadd -a keywords
    }
    compdef _curr_complete curr

**csh/tcsh:** Add the contents of [curr.csh](https://raw.githubusercontent.com/dmcbane/curd/master/curr.csh) into your .cshrc or .tcshrc.  Since csh has no functions, `curr` is an alias, and the `complete` builtin (tcsh) provides keyword completion.

    alias curr 'cd "`curd \!*`"'
    complete curr 'p/1/`curd ls -k`/'


### Shell Completion

CURD can generate completion scripts for bash, fish, and zsh with the `completions` command. If you omit the shell, CURD detects it from the `SHELL` environment variable.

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

**More accurate tracking.** Shell history records commands, not where they ran, so a relative `cd src` is a guess. A small hook records every directory change exactly, including `pushd`, `popd` and zsh's `AUTO_CD`:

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
    curd hook [<shell>]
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

    Record every directory change for more accurate learning. SHELL may be
    bash, fish, pwsh, or zsh. Add the matching line to your shell startup:
        eval "$(curd hook bash)"        (~/.bashrc; zsh: ~/.zshrc)
        curd hook fish | source         (~/.config/fish/config.fish)

    Used by shell completion scripts.
        curd comp curd ls -

    Generate a shell completion script. SHELL may be bash, fish, or zsh; if
    omitted, the shell is detected from the SHELL environment variable.
        curd completions bash > ~/.curd_completion.bash
```


