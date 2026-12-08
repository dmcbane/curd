# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

CURD (Change to one of a User's Recurrent Directories) is a Go-based command-line tool for quick directory navigation. It allows users to save frequently visited directories with keywords and quickly jump to them. The tool works across multiple platforms (Windows, macOS, Linux) and shell environments.

## Build and Development Commands

**Note**: If you encounter Go version conflicts, use the provided shell scripts or prefix commands with `unset GOROOT &&`.

```bash
# Build the application
./build.sh
# Or: unset GOROOT && go build

# Run all tests
./test.sh
# Or: unset GOROOT && go test ./...

# Install the application to GOPATH/bin
unset GOROOT && go install github.com/dmcbane/curd/v3@v3.0.0

# Run tests for a specific package
unset GOROOT && go test ./config
unset GOROOT && go test ./execute

# Run tests with verbose output
unset GOROOT && go test -v ./...

# Run a specific test
unset GOROOT && go test -run TestExecuteCommand_Save ./execute

# Clean up dependencies
unset GOROOT && go mod tidy
```

## Architecture

The codebase is organized into five packages:

1. **args** (`args/args.go`): Command-line argument parsing using docopt-go library. Handles all CLI argument parsing and validation.

2. **config** (`config/config.go`): Configuration file management using YAML. Manages reading/writing the `.curdrc` configuration file that stores saved directory paths.

3. **execute** (`execute/execute.go`): Core command execution logic. Implements all CURD commands (clean, list, save, remove, read) and bash completion. `learn_cmd.go` holds learn/pin and the lazy refresh; `hook.go` generates the directory-tracking shell snippets.

4. **history** (`history/`): Parses bash, zsh (extended format, metafied bytes), fish and PowerShell history plus curd's own visits log, and replays `cd` commands into directory visits (`Resolver`). `Discover` finds history files from an injectable `Env`.

5. **learn** (`learn/`): Ranks visits with exponential decay (7-day half-life), filters, assigns sticky collision-free keywords, consumes the visits log (rename aside, fold into stored scores, delete after the learned file is written).

The main entry point (`main.go`) orchestrates these packages:
1. Parses arguments via `args.NewArgs()`
2. Loads configuration via `config.NewConfig()`
3. Executes commands via `execute.ExecuteCommand()`

## Key Implementation Details

- **Configuration Storage**: Paths are stored in a YAML file (default: `~/.curdrc`) as a map of keyword->path pairs
- **Learned Entries**: Stored separately in `<config>.learned` (`config.Learned`), never in `.curdrc`. `Config.Lookup`/`AllPaths` merge them, saved entries winning. No learned file means learning is off. Lazy refresh runs on read and `ls`, never on `ls -k` or completion, and must only write to stderr because `curr` cds to stdout
- **Visits Log**: Written by the `curd hook` snippets as `epoch<TAB>dir` lines; its default location in the snippets must match `history.VisitsLogPath`
- **Default Keyword**: The "default" keyword is special and used when no keyword is specified
- **Shell Integration**: Since Go programs can't change the parent shell's directory, CURD outputs the path to STDOUT, and shell wrapper functions (`curr.*` files) handle the actual directory change
- **Shell Completion**: Dynamic suggestion helper is `BashCompletionHelper` in the execute package (invoked via `curd completion`). Completion scripts for bash/fish/zsh are generated on demand by `GenerateCompletions` in `execute/completions.go` (invoked via `curd completions [<shell>]`)

## Testing

The project has comprehensive test coverage in:
- `config/config_test.go`: Tests configuration file operations
- `execute/execute_test.go`: Tests all command execution paths
- `execute/learn_test.go`, `execute/hook_test.go`: learn/pin/lazy refresh, and the hook snippets run in real bash/zsh/fish (skipped when a shell is missing)
- `history/`, `learn/`, `args/`: parser, resolver, ranking, keyword and CLI parsing tests

Tests that touch learning must isolate `HOME` and the XDG/HISTFILE variables, and clear the default `/tmp` exclude, since `t.TempDir()` lives under `/tmp`.

Tests use temporary files and directories to avoid affecting the real filesystem.