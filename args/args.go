package args

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/docopt/docopt-go"
)

// VERSION is the curd release version.
const VERSION = "3.0.0"

// ErrExit reports that help or version output was printed and the program
// should exit successfully without running a command.
var ErrExit = errors.New("exit requested")

type Args struct {
	ConfigFile   string
	Keyword      string
	Clean        bool
	List         bool
	Read         bool
	Remove       bool
	Save         bool
	Directory    string
	Verbose      bool
	KeywordsOnly bool
	Completion   bool
	Cmdline      []string

	GenerateCompletions bool
	Shell               string

	Hook         bool
	Learn        bool
	Pin          bool
	Top          int
	HistoryFiles []string
	DryRun       bool

	Init  bool
	Track bool
}

func getDefaultConfigurationFilename() string {
	const defaultConfig = ".curdrc"
	var home string
	if runtime.GOOS == "windows" {
		home = os.Getenv("USERPROFILE")
	} else {
		home = os.Getenv("HOME")
	}
	if home == "" {
		// Fall back to current directory if home is not defined
		home = "."
		fmt.Fprintf(os.Stderr, "Warning: HOME/USERPROFILE not set, using current directory for config\n")
	}
	return filepath.Join(home, defaultConfig)
}

func generateUsage(version, defaultConfig string) string {
	usage := `CURD - Change to one of a User's Recurrent Directories <<version>>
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
    --config=<file>  Specify configuration filename [default: <<replaceme>>].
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

    Used by shell completion scripts.
        curd comp curd ls -

    Generate a shell completion script. SHELL may be bash, fish, or zsh; if
    omitted, the shell is detected from the SHELL environment variable.
        curd completions bash > ~/.curd_completion.bash

`

	usage = strings.Replace(usage, "<<version>>", version, 1)
	usage = strings.Replace(usage, "<<replaceme>>", defaultConfig, 1)
	return usage
}

// parseDocoptArgs parses argv (os.Args[1:] when nil). It returns ErrExit
// after printing help or version output.
func parseDocoptArgs(usage, versionUser string, argv []string) (map[string]interface{}, error) {
	parser := &docopt.Parser{HelpHandler: docopt.PrintHelpAndExit, OptionsFirst: false, SkipHelpFlags: false}
	arguments, err := parser.ParseArgs(usage, argv, versionUser)
	if err != nil {
		return nil, err
	}

	if arguments["help"].(bool) {
		fmt.Println(usage)
		return nil, ErrExit
	}
	if arguments["version"].(bool) {
		fmt.Println(versionUser)
		return nil, ErrExit
	}
	return arguments, nil
}

func mapArguments(arguments map[string]interface{}, defaultConfig string) (*Args, error) {
	configFile, _ := arguments["--config"].(string)
	directory, _ := arguments["--dir"].(string)
	keywordsOnlyBool := arguments["--keywords-only"].(bool)
	keyword, _ := arguments["KEYWORD"].(string)
	cleanBool := arguments["clean"].(bool)
	listBool := arguments["list"].(bool) || arguments["ls"].(bool)
	removeBool := arguments["remove"].(bool) || arguments["rm"].(bool)
	saveBool := arguments["save"].(bool)
	completionBool := arguments["completion"].(bool) || arguments["comp"].(bool)
	generateCompletionsBool := arguments["completions"].(bool)
	shell, _ := arguments["<shell>"].(string)
	hookBool := arguments["hook"].(bool)
	learnBool := arguments["learn"].(bool)
	pinBool := arguments["pin"].(bool)
	initBool := arguments["init"].(bool)
	trackBool := arguments["--track"].(bool)
	dryRunBool := arguments["--dry-run"].(bool)
	historyFiles, _ := arguments["--history"].([]string)
	top := 0
	if topStr, ok := arguments["--top"].(string); ok {
		n, err := strconv.Atoi(topStr)
		if err != nil || n < 1 {
			return nil, fmt.Errorf("--top must be a positive whole number, got %q", topStr)
		}
		top = n
	}
	readBool := !cleanBool && !listBool && !removeBool && !saveBool && !completionBool && !generateCompletionsBool &&
		!hookBool && !learnBool && !pinBool && !initBool
	verboseBool := arguments["--verbose"].(bool)
	cmdline := arguments["CMDLINE"].([]string)

	if configFile == "" {
		configFile = defaultConfig
	}

	if directory == "<current directory>" {
		directory = ""
	}

	if keyword == "" {
		keyword = "default"
	}

	return &Args{
		ConfigFile:   configFile,
		Keyword:      keyword,
		Clean:        cleanBool,
		List:         listBool,
		Read:         readBool,
		Remove:       removeBool,
		Save:         saveBool,
		Directory:    directory,
		Verbose:      verboseBool,
		KeywordsOnly: keywordsOnlyBool,
		Completion:   completionBool,
		Cmdline:      cmdline,

		GenerateCompletions: generateCompletionsBool,
		Shell:               shell,

		Hook:         hookBool,
		Learn:        learnBool,
		Pin:          pinBool,
		Top:          top,
		HistoryFiles: historyFiles,
		DryRun:       dryRunBool,

		Init:  initBool,
		Track: trackBool,
	}, nil
}

// logVerbose dumps the parsed arguments to stderr. It must not use stdout:
// curr changes to whatever `curd get` prints there.
func logVerbose(a *Args) {
	if a.Verbose {
		fmt.Fprintf(os.Stderr, "ConfigFile:   %v\n", a.ConfigFile)
		fmt.Fprintf(os.Stderr, "Keyword:      %v\n", a.Keyword)
		fmt.Fprintf(os.Stderr, "Clean:        %v\n", a.Clean)
		fmt.Fprintf(os.Stderr, "List:         %v\n", a.List)
		fmt.Fprintf(os.Stderr, "Read:         %v\n", a.Read)
		fmt.Fprintf(os.Stderr, "Remove:       %v\n", a.Remove)
		fmt.Fprintf(os.Stderr, "Save:         %v\n", a.Save)
		fmt.Fprintf(os.Stderr, "Directory:    %v\n", a.Directory)
		fmt.Fprintf(os.Stderr, "Verbose:      %v\n", a.Verbose)
		fmt.Fprintf(os.Stderr, "KeywordsOnly: %v\n", a.KeywordsOnly)
		fmt.Fprintf(os.Stderr, "Completion:   %v\n", a.Completion)
		fmt.Fprintf(os.Stderr, "Cmdline:      %v\n", a.Cmdline)
		fmt.Fprintf(os.Stderr, "GenerateCompletions: %v\n", a.GenerateCompletions)
		fmt.Fprintf(os.Stderr, "Shell:               %v\n", a.Shell)
		fmt.Fprintf(os.Stderr, "Hook:         %v\n", a.Hook)
		fmt.Fprintf(os.Stderr, "Learn:        %v\n", a.Learn)
		fmt.Fprintf(os.Stderr, "Pin:          %v\n", a.Pin)
		fmt.Fprintf(os.Stderr, "Top:          %v\n", a.Top)
		fmt.Fprintf(os.Stderr, "HistoryFiles: %v\n", a.HistoryFiles)
		fmt.Fprintf(os.Stderr, "DryRun:       %v\n", a.DryRun)
		fmt.Fprintf(os.Stderr, "Init:         %v\n", a.Init)
		fmt.Fprintf(os.Stderr, "Track:        %v\n", a.Track)
	}
}

// parseArgv parses argv against the usage, with defaultConfig as the
// --config default.
func parseArgv(argv []string, defaultConfig string) (*Args, error) {
	versionUser := fmt.Sprintf("Curd %v", VERSION)
	usage := generateUsage(VERSION, defaultConfig)
	arguments, err := parseDocoptArgs(usage, versionUser, argv)
	if err != nil {
		return nil, err
	}
	return mapArguments(arguments, defaultConfig)
}

// NewArgs parses the process command line. It returns ErrExit when help or
// version output was printed.
func NewArgs() (*Args, error) {
	args, err := parseArgv(nil, getDefaultConfigurationFilename())
	if err != nil {
		return nil, err
	}
	logVerbose(args)
	return args, nil
}
