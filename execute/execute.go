package execute

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dmcbane/curd/v3/args"
	"github.com/dmcbane/curd/v3/config"
)

// commands lists every curd command, as completion offers them.
var commands = []string{"clean", "completions", "get", "hook", "init", "learn", "list", "ls", "pin", "remove", "rm", "save"}

// ExecuteCommand runs the commands that work on the configuration. init, hook
// and completions are not among them: main.run sends those to their
// generators before the configuration is loaded.
func ExecuteCommand(a args.Args, c config.Config) error {
	// Learned entries refresh lazily for keyword lookups and the full
	// listing, but never for `ls -k` or completion, which run on every tab
	// press.
	if a.Read || (a.List && !a.KeywordsOnly) {
		lazyRefresh(&c)
	}

	switch {
	case a.Clean:
		return clean(a, &c)
	case a.Completion:
		{
			BashCompletionHelper(a.Cmdline, c.AllPaths())
		}
	case a.Learn:
		{
			if err := runLearn(a, &c); err != nil {
				return err
			}
		}
	case a.Pin:
		{
			if err := pin(a, &c); err != nil {
				return err
			}
		}
	case a.List:
		{
			// sort the keys of the arguments map
			all := c.AllPaths()
			var keys []string
			for k := range all {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			if a.KeywordsOnly {
				// ls -k feeds tab completion, so it lists only keywords
				// that are safe to insert into a command line.
				fmt.Println(strings.Join(getAvailableKeywords(all), "  "))
			} else {
				for _, v := range keys {
					if _, learned, _ := c.Lookup(v); learned {
						fmt.Printf("%s - %s (learned)\n", v, all[v])
					} else {
						fmt.Printf("%s - %s\n", v, all[v])
					}
				}
				learnedCount, learnedFrom := 0, "learning is off"
				if c.Learned != nil {
					learnedCount, learnedFrom = len(c.Learned.Entries), c.Learned.File
				}
				verbosef(a, "%d saved in %s, %d learned (%s)", len(c.Paths), c.ConfigFile, learnedCount, learnedFrom)
				for _, v := range keys {
					if err := config.ValidateKeyword(v); err != nil {
						fmt.Fprintf(os.Stderr, "curd: %v; it is left out of tab completion, so save the path under a new keyword and remove this one\n", err)
					}
				}
			}
		}

	case a.Remove:
		{
			if path, learned, ok := c.Lookup(a.Keyword); ok && learned {
				// Forget the learned entry and keep it from coming back.
				delete(c.Learned.Entries, a.Keyword)
				if !c.Learned.IsIgnored(path) {
					c.Learned.Ignored = append(c.Learned.Ignored, path)
				}
				if err := c.Learned.Write(); err != nil {
					return err
				}
				verbosef(a, "removed learned %q (%s) from %s; its directory is on the ignore list, so learn won't add it back", a.Keyword, path, c.Learned.File)
				return nil
			} else if !ok {
				return fmt.Errorf("%q does not exist in %s", a.Keyword, c.ConfigFile)
			}
			path := c.Paths[a.Keyword]
			delete(c.Paths, a.Keyword)
			if err := c.WriteConfig(); err != nil {
				return err
			}
			verbosef(a, "removed %q (%s) from %s", a.Keyword, path, c.ConfigFile)
		}
	case a.Save:
		{
			if err := config.ValidateKeyword(a.Keyword); err != nil {
				return err
			}
			if a.Directory == "" {
				pwd, err := os.Getwd()
				if err != nil {
					return err
				}
				c.Paths[a.Keyword] = pwd
			} else {
				// Refuse a ".." path element. Names that merely contain
				// two dots, such as my..dir, are ordinary directories.
				for _, part := range strings.FieldsFunc(a.Directory, isPathSeparator) {
					if part == ".." {
						return fmt.Errorf("invalid directory path %q: path traversal not allowed", a.Directory)
					}
				}
				info, err := os.Stat(a.Directory)
				if err != nil {
					return fmt.Errorf("directory %q does not exist: %w", a.Directory, err)
				}
				// curr changes to the saved path, so it must be a directory.
				if !info.IsDir() {
					return fmt.Errorf("%q is not a directory", a.Directory)
				}

				abspath, err := filepath.Abs(filepath.Clean(a.Directory))
				if err != nil {
					return fmt.Errorf("failed to get absolute path for %q: %w", a.Directory, err)
				}
				c.Paths[a.Keyword] = abspath
			}
			if err := c.WriteConfig(); err != nil {
				return err
			}
			verbosef(a, "saved %q -> %s in %s", a.Keyword, c.Paths[a.Keyword], c.ConfigFile)
		}
	case a.Read:
		{
			if val, learned, exists := c.Lookup(a.Keyword); exists {
				if learned {
					verbosef(a, "%q -> %s (learned in %s)", a.Keyword, val, c.Learned.File)
				} else {
					verbosef(a, "%q -> %s (saved in %s)", a.Keyword, val, c.ConfigFile)
				}
				fmt.Println(val)
			} else {
				return fmt.Errorf("%q does not exist in %s", a.Keyword, c.ConfigFile)
			}
		}
	default:
		// init, hook and completions need no configuration; main.run
		// handles them before loading it.
		return fmt.Errorf("ExecuteCommand cannot run this command; init, hook and completions are handled by their generators")
	}
	return nil
}

// clean removes saved and learned entries whose directories no longer
// exist, except "default", and says what it removed. Each file is written
// only when something was removed from it.
func clean(a args.Args, c *config.Config) error {
	learnedTotal := 0
	if c.Learned != nil {
		learnedTotal = len(c.Learned.Entries)
	}
	verbosef(a, "checked %d saved and %d learned entries", len(c.Paths), learnedTotal)
	type removal struct {
		keyword, path string
		learned       bool
	}
	var removed []removal
	for k, v := range c.Paths {
		if k != "default" && isMissing(v) {
			delete(c.Paths, k)
			removed = append(removed, removal{k, v, false})
		}
	}
	if len(removed) > 0 {
		if err := c.WriteConfig(); err != nil {
			return err
		}
	}
	if c.Learned != nil {
		savedCount := len(removed)
		for k, v := range c.Learned.Entries {
			if isMissing(v) {
				delete(c.Learned.Entries, k)
				removed = append(removed, removal{k, v, true})
			}
		}
		if len(removed) > savedCount {
			if err := c.Learned.Write(); err != nil {
				return err
			}
		}
	}
	if len(removed) == 0 {
		fmt.Println("Nothing to clean: every saved and learned directory exists.")
		return nil
	}
	sort.Slice(removed, func(i, j int) bool {
		if removed[i].learned != removed[j].learned {
			return !removed[i].learned
		}
		return removed[i].keyword < removed[j].keyword
	})
	width := 0
	for _, r := range removed {
		if len(r.keyword) > width {
			width = len(r.keyword)
		}
	}
	noun := "entries"
	if len(removed) == 1 {
		noun = "entry"
	}
	fmt.Printf("Removed %d %s:\n", len(removed), noun)
	for _, r := range removed {
		line := fmt.Sprintf("  %-*s  %s", width, r.keyword, r.path)
		if r.learned {
			line += "  (learned)"
		}
		fmt.Println(line)
	}
	return nil
}

// verbosef reports on stderr what a command did, when --verbose is set.
// Stdout is reserved for command output: curr changes to whatever
// `curd get` prints there.
func verbosef(a args.Args, format string, v ...interface{}) {
	if a.Verbose {
		fmt.Fprintf(os.Stderr, "curd: "+format+"\n", v...)
	}
}

// isMissing reports whether path no longer exists. Other stat errors, such
// as a permission problem, keep the entry.
func isMissing(path string) bool {
	_, err := os.Stat(path)
	return os.IsNotExist(err)
}

// isPathSeparator reports whether r separates path elements. '/' counts on
// every platform because Windows accepts it too.
func isPathSeparator(r rune) bool {
	return r == '/' || r == filepath.Separator
}

// Helper functions for slice operations
func contains(slice []string, item string) bool {
	for _, value := range slice {
		if value == item {
			return true
		}
	}
	return false
}

func containsAny(slice []string, checks ...string) bool {
	for _, value := range checks {
		if contains(slice, value) {
			return true
		}
	}
	return false
}

// getAvailableKeywords returns the sorted keywords to offer for completion:
// all but "default" and any keyword that is unsafe to insert into a command
// line (see config.ValidateKeyword).
func getAvailableKeywords(paths map[string]string) []string {
	var sortedKeys []string
	for k := range paths {
		if k != "default" && config.ValidateKeyword(k) == nil {
			sortedKeys = append(sortedKeys, k)
		}
	}
	sort.Strings(sortedKeys)
	return sortedKeys
}

// addBasicOptions adds standard command-line options based on context
func addBasicOptions(currentValues []string, prefix string) []string {
	var options []string

	// Add help and version options
	if prefix == "--" {
		options = append(options, "--help", "--version")
	} else if prefix == "-" {
		options = append(options, "-h", "--help", "-V", "--version")
	} else if prefix == "" {
		// When no prefix, include both short and long forms
		options = append(options, "-h", "--help", "-V", "--version")
	}

	// Add config option if not present
	if !contains(currentValues, "--config") {
		options = append(options, "--config")
	}

	// Add verbose option if not present
	if !containsAny(currentValues, "-v", "--verbose") {
		if prefix == "-" || prefix == "" {
			options = append(options, "-v", "--verbose")
		} else if prefix == "--" {
			options = append(options, "--verbose")
		}
	}

	return options
}

func BashCompletionHelper(cmdline []string, paths map[string]string) {
	currentValues := cmdline[1:]
	var availableCompletions []string

	// Skip completion if help/version/completion commands are present
	if containsAny(currentValues, "-h", "--help", "help", "-V", "--version", "version", "completion", "comp") {
		fmt.Println(strings.Join(availableCompletions, " "))
		return
	}

	// Determine what kind of completion is needed
	var prefix string
	if contains(currentValues, "--") {
		prefix = "--"
	} else if contains(currentValues, "-") {
		prefix = "-"
	}

	// Add basic options (help, version, config, verbose)
	availableCompletions = append(availableCompletions, addBasicOptions(currentValues, prefix)...)

	// Handle special case: --config was provided, load that config
	if contains(currentValues, "--config") && prefix == "" {
		for i, s := range currentValues {
			if s == "--config" && len(currentValues) > i+1 {
				if c, err := config.NewConfig(currentValues[i+1]); err == nil {
					paths = c.AllPaths()
				}
				break
			}
		}
	}

	// Command-specific completions
	if prefix == "" {
		// Check which command is being used
		hasCommand := containsAny(currentValues, commands...)

		if !hasCommand {
			// No command yet - offer all commands and keywords
			availableCompletions = append(availableCompletions, commands...)
			availableCompletions = append(availableCompletions, getAvailableKeywords(paths)...)
		} else {
			// Command-specific options
			if containsAny(currentValues, "ls", "list") && !containsAny(currentValues, "-k", "--keywords-only") {
				availableCompletions = append(availableCompletions, "-k", "--keywords-only")
			}
			if contains(currentValues, "save") && !contains(currentValues, "--dir") {
				availableCompletions = append(availableCompletions, "--dir")
			}
			if containsAny(currentValues, "rm", "remove", "pin", "get") {
				availableCompletions = append(availableCompletions, getAvailableKeywords(paths)...)
			}
			if contains(currentValues, "learn") {
				availableCompletions = append(availableCompletions, learnOptions(currentValues)...)
			}
			if contains(currentValues, "init") && !contains(currentValues, "--track") {
				availableCompletions = append(availableCompletions, "--track")
			}
		}
	} else if prefix == "--" {
		// Long option specific completions
		if contains(currentValues, "save") && !contains(currentValues, "--dir") {
			availableCompletions = append(availableCompletions, "--dir")
		}
		if containsAny(currentValues, "ls", "list") && !contains(currentValues, "--keywords-only") {
			availableCompletions = append(availableCompletions, "--keywords-only")
		}
		if contains(currentValues, "learn") {
			availableCompletions = append(availableCompletions, learnOptions(currentValues)...)
		}
	} else if prefix == "-" {
		// Short and long option completions
		if contains(currentValues, "save") && !contains(currentValues, "--dir") {
			availableCompletions = append(availableCompletions, "--dir")
		}
		if containsAny(currentValues, "ls", "list") && !containsAny(currentValues, "-k", "--keywords-only") {
			availableCompletions = append(availableCompletions, "-k", "--keywords-only")
		}
		if contains(currentValues, "learn") {
			availableCompletions = append(availableCompletions, learnOptions(currentValues)...)
		}
	}

	fmt.Println(strings.Join(availableCompletions, " "))
}
