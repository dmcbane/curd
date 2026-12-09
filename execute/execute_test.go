package execute_test

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/dmcbane/curd/v3/args"
	"github.com/dmcbane/curd/v3/config"
	"github.com/dmcbane/curd/v3/execute"
)

func TestExecuteCommand_Clean(t *testing.T) {
	tempDir := t.TempDir()
	existingFile := filepath.Join(tempDir, "existing_file.txt")
	nonExistingFile := filepath.Join(tempDir, "non_existing_file.txt")

	if err := os.WriteFile(existingFile, []byte("content"), 0644); err != nil {
		t.Fatalf("Failed to create existing file: %v", err)
	}

	initialPaths := map[string]string{
		"exist":    existingFile,
		"nonexist": nonExistingFile,
		"default":  "/some/default/path",
	}
	configFilePath := createTempConfigFile(t, initialPaths)
	defer os.Remove(configFilePath)

	mockArgs := args.Args{Clean: true, ConfigFile: configFilePath}
	cfg, err := config.NewConfig(configFilePath)
	if err != nil {
		t.Fatalf("Failed to create config: %v", err)
	}
	err = execute.ExecuteCommand(mockArgs, *cfg)
	if err != nil {
		t.Errorf("ExecuteCommand(Clean) failed: %v", err)
	}

	// Re-read config to verify changes
	updatedCfg, err := config.NewConfig(configFilePath)
	if err != nil {
		t.Fatalf("Failed to re-read config after clean: %v", err)
	}

	expectedPaths := map[string]string{
		"exist":   existingFile,
		"default": "/some/default/path",
	}

	if len(updatedCfg.Paths) != len(expectedPaths) {
		t.Errorf("Expected %d paths after clean, got %d", len(expectedPaths), len(updatedCfg.Paths))
	}
	for k, v := range expectedPaths {
		if val, ok := updatedCfg.Paths[k]; !ok || val != v {
			t.Errorf("Path mismatch for %q: expected %q, got %q", k, v, val)
		}
	}
	if _, ok := updatedCfg.Paths["nonexist"]; ok {
		t.Errorf("nonexist path was not removed")
	}
}

func TestExecuteCommand_Completion(t *testing.T) {
	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	mockArgs := args.Args{Completion: true, Cmdline: []string{"curd", "ls", "-"}, ConfigFile: "/tmp/nonexistent"}
	paths := map[string]string{"foo": "/path/to/foo", "bar": "/path/to/bar"}
	mockConfig := config.Config{Paths: paths}

	err := execute.ExecuteCommand(mockArgs, mockConfig)
	if err != nil {
		t.Errorf("ExecuteCommand(Completion) failed: %v", err)
	}

	w.Close()
	os.Stdout = oldStdout // Restore stdout
	out, _ := io.ReadAll(r)

	expectedOutput := "-h --help -V --version --config -v --verbose -k --keywords-only\n"
	if string(out) != expectedOutput {
		t.Errorf("Expected output %q, got %q", expectedOutput, string(out))
	}
}

func TestExecuteCommand_List(t *testing.T) {
	paths := map[string]string{
		"default": "/default/path",
		"proj1":   "/path/to/proj1",
		"proj2":   "/path/to/proj2",
	}
	configFilePath := createTempConfigFile(t, paths)
	defer os.Remove(configFilePath)

	cfg, _ := config.NewConfig(configFilePath)

	testCases := []struct {
		name           string
		args           args.Args
		expectedOutput string
	}{
		{
			name:           "list all (default)",
			args:           args.Args{List: true, ConfigFile: configFilePath, KeywordsOnly: false},
			expectedOutput: "default - /default/path\nproj1 - /path/to/proj1\nproj2 - /path/to/proj2\n",
		},
		{
			name:           "list keywords only",
			args:           args.Args{List: true, ConfigFile: configFilePath, KeywordsOnly: true},
			expectedOutput: "proj1  proj2\n", // Default keyword is excluded
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			err := execute.ExecuteCommand(tc.args, *cfg)
			if err != nil {
				t.Errorf("ExecuteCommand(List) failed: %v", err)
			}

			w.Close()
			os.Stdout = oldStdout
			out, _ := io.ReadAll(r)

			// Due to map iteration order, sort the output lines for comparison
			actualLines := strings.Split(strings.TrimSpace(string(out)), "\n")
			sort.Strings(actualLines)
			expectedLines := strings.Split(strings.TrimSpace(tc.expectedOutput), "\n")
			sort.Strings(expectedLines)

			if len(actualLines) != len(expectedLines) {
				t.Errorf("Expected %d lines, got %d. Actual: %q, Expected: %q", len(expectedLines), len(actualLines), string(out), tc.expectedOutput)
			} else {
				for i := range actualLines {
					if actualLines[i] != expectedLines[i] {
						t.Errorf("Line %d mismatch: Expected %q, Got %q. Actual: %q, Expected: %q", i, expectedLines[i], actualLines[i], string(out), tc.expectedOutput)
					}
				}
			}
		})
	}
}

func TestExecuteCommand_Remove(t *testing.T) {
	initialPaths := map[string]string{
		"key1":    "/path/to/key1",
		"key2":    "/path/to/key2",
		"default": "/default/path",
	}
	configFilePath := createTempConfigFile(t, initialPaths)
	defer os.Remove(configFilePath)

	mockArgs := args.Args{Remove: true, Keyword: "key1", ConfigFile: configFilePath}
	cfg, err := config.NewConfig(configFilePath)
	if err != nil {
		t.Fatalf("Failed to create config: %v", err)
	}

	err = execute.ExecuteCommand(mockArgs, *cfg)
	if err != nil {
		t.Errorf("ExecuteCommand(Remove) failed: %v", err)
	}

	updatedCfg, err := config.NewConfig(configFilePath)
	if err != nil {
		t.Fatalf("Failed to re-read config after remove: %v", err)
	}

	expectedPaths := map[string]string{
		"key2":    "/path/to/key2",
		"default": "/default/path",
	}

	if len(updatedCfg.Paths) != len(expectedPaths) {
		t.Errorf("Expected %d paths after remove, got %d", len(expectedPaths), len(updatedCfg.Paths))
	}
	for k, v := range expectedPaths {
		if val, ok := updatedCfg.Paths[k]; !ok || val != v {
			t.Errorf("Path mismatch for %q: expected %q, got %q", k, v, val)
		}
	}
	if _, ok := updatedCfg.Paths["key1"]; ok {
		t.Errorf("key1 path was not removed")
	}
}

func TestExecuteCommand_Save(t *testing.T) {
	tempDir := t.TempDir()
	configFilePath := createTempConfigFile(t, map[string]string{})
	defer os.Remove(configFilePath)

	// Test saving current directory
	t.Run("save current directory", func(t *testing.T) {
		oldPwd, _ := os.Getwd()
		os.Chdir(tempDir) // Change to temp directory for testing
		defer os.Chdir(oldPwd)

		// Derive the expected path the same way ExecuteCommand does, via
		// os.Getwd(). On some platforms (e.g. macOS, where /var is a symlink
		// to /private/var) Getwd resolves symlinks, so comparing against the
		// raw tempDir would spuriously fail.
		expectedPath, err := os.Getwd()
		if err != nil {
			t.Fatalf("Failed to get working directory: %v", err)
		}

		mockArgs := args.Args{Save: true, Keyword: "testkey", ConfigFile: configFilePath, Directory: ""}
		cfg, _ := config.NewConfig(configFilePath)

		if err := execute.ExecuteCommand(mockArgs, *cfg); err != nil {
			t.Errorf("ExecuteCommand(Save current) failed: %v", err)
		}

		updatedCfg, _ := config.NewConfig(configFilePath)
		if val, ok := updatedCfg.Paths["testkey"]; !ok || val != expectedPath {
			t.Errorf("Expected %q, got %q for saved path", expectedPath, val)
		}
	})

	// Test saving a specified directory
	t.Run("save specified directory", func(t *testing.T) {
		testDir := filepath.Join(t.TempDir(), "sub_dir")
		if err := os.Mkdir(testDir, 0755); err != nil {
			t.Fatalf("Failed to create test directory: %v", err)
		}

		mockArgs := args.Args{Save: true, Keyword: "anotherkey", ConfigFile: configFilePath, Directory: testDir}
		cfg, _ := config.NewConfig(configFilePath)

		err := execute.ExecuteCommand(mockArgs, *cfg)
		if err != nil {
			t.Errorf("ExecuteCommand(Save specified) failed: %v", err)
		}

		updatedCfg, _ := config.NewConfig(configFilePath)
		absTestDir, _ := filepath.Abs(filepath.Clean(testDir))
		if val, ok := updatedCfg.Paths["anotherkey"]; !ok || val != absTestDir {
			t.Errorf("Expected %q, got %q for saved path", absTestDir, val)
		}
	})

	t.Run("save non-existent specified directory", func(t *testing.T) {
		nonExistentDir := filepath.Join(t.TempDir(), "nonexistent")
		mockArgs := args.Args{Save: true, Keyword: "badkey", ConfigFile: configFilePath, Directory: nonExistentDir}
		cfg, _ := config.NewConfig(configFilePath)

		err := execute.ExecuteCommand(mockArgs, *cfg)
		if err == nil {
			t.Error("Expected an error for saving non-existent directory, but got none")
		}
	})
}

func TestExecuteCommand_Read(t *testing.T) {
	paths := map[string]string{
		"default": "/default/path",
		"proj1":   "/path/to/proj1",
	}
	configFilePath := createTempConfigFile(t, paths)
	defer os.Remove(configFilePath)

	cfg, _ := config.NewConfig(configFilePath)

	testCases := []struct {
		name           string
		args           args.Args
		expectedOutput string
		expectError    bool
	}{
		{
			name:           "read existing keyword",
			args:           args.Args{Read: true, Keyword: "proj1", ConfigFile: configFilePath},
			expectedOutput: "/path/to/proj1\n",
			expectError:    false,
		},
		{
			name:           "read non-existent keyword",
			args:           args.Args{Read: true, Keyword: "nonexistent", ConfigFile: configFilePath},
			expectedOutput: "",
			expectError:    true,
		},
		{
			name:           "read default keyword",
			args:           args.Args{Read: true, Keyword: "default", ConfigFile: configFilePath},
			expectedOutput: "/default/path\n",
			expectError:    false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			err := execute.ExecuteCommand(tc.args, *cfg)

			w.Close()
			os.Stdout = oldStdout
			out, _ := io.ReadAll(r)

			if tc.expectError {
				if err == nil {
					t.Errorf("Expected an error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if string(out) != tc.expectedOutput {
					t.Errorf("Expected output %q, got %q", tc.expectedOutput, string(out))
				}
			}
		})
	}
}

func TestGenerateCompletions(t *testing.T) {
	testCases := []struct {
		shell    string
		contains []string
	}{
		{
			shell: "bash",
			contains: []string{
				"complete -F _completions_curd curd",
				"complete -F _completions_curr curr",
				"curd completion --",
				"curd ls -k",
			},
		},
		{
			shell: "zsh",
			contains: []string{
				"#compdef curd curr",
				"compdef _curd_complete curd",
				"compdef _curr_complete curr",
				"curd completion --",
				"curd ls -k",
			},
		},
		{
			shell: "fish",
			contains: []string{
				"complete -c curd",
				"complete -c curr",
				"curd completion --",
				"curd ls -k",
				// Keywords are joined with two spaces, so empty elements must
				// be discarded when splitting.
				"string split -n ' '",
				// --config takes a file and --dir a directory; both need path
				// completion even though the command is otherwise -f.
				"-l config",
				"-l dir",
				"__fish_complete_directories",
				// Fish autoloads a completion file by command name, so the
				// script must document the two-name install.
				"completions/curr.fish",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.shell, func(t *testing.T) {
			var genErr error
			out := captureStdout(t, func() {
				genErr = execute.GenerateCompletions(tc.shell)
			})
			if genErr != nil {
				t.Fatalf("GenerateCompletions(%q) returned error: %v", tc.shell, genErr)
			}
			for _, want := range tc.contains {
				if !strings.Contains(out, want) {
					t.Errorf("GenerateCompletions(%q) output missing %q.\nGot:\n%s", tc.shell, want, out)
				}
			}
		})
	}
}

func TestGenerateCompletions_Unsupported(t *testing.T) {
	out := captureStdout(t, func() {
		err := execute.GenerateCompletions("tcsh")
		if err == nil {
			t.Error("Expected an error for unsupported shell, but got none")
		}
	})
	if out != "" {
		t.Errorf("Expected no output for unsupported shell, got %q", out)
	}
}

func TestGenerateCompletions_DetectFromEnv(t *testing.T) {
	t.Setenv("SHELL", "/usr/bin/fish")
	var genErr error
	out := captureStdout(t, func() {
		genErr = execute.GenerateCompletions("")
	})
	if genErr != nil {
		t.Fatalf("GenerateCompletions(\"\") returned error: %v", genErr)
	}
	if !strings.Contains(out, "complete -c curd") {
		t.Errorf("Expected fish completion when SHELL=/usr/bin/fish, got:\n%s", out)
	}
}

func TestGenerateCompletions_DetectUnset(t *testing.T) {
	t.Setenv("SHELL", "")
	out := captureStdout(t, func() {
		err := execute.GenerateCompletions("")
		if err == nil {
			t.Error("Expected an error when shell cannot be detected, but got none")
		}
	})
	if out != "" {
		t.Errorf("Expected no output when shell cannot be detected, got %q", out)
	}
}

func TestBashCompletionHelper(t *testing.T) {
	paths := map[string]string{"foo": "/path/to/foo", "bar": "/path/to/bar", "default": "/default/path"}

	testCases := []struct {
		name           string
		cmdline        []string
		expectedOutput string
	}{
		{
			name:           "completion for -- option",
			cmdline:        []string{"curd", "--"},
			expectedOutput: "--help --version --config --verbose\n",
		},
		{
			name:           "completion for - option",
			cmdline:        []string{"curd", "-"},
			expectedOutput: "-h --help -V --version --config -v --verbose\n",
		},
		{
			name:           "completion for command",
			cmdline:        []string{"curd", ""},
			expectedOutput: "-h --help -V --version --config -v --verbose clean completions get hook init learn list ls pin remove rm save bar foo\n",
		},
		{
			name:           "completion for ls",
			cmdline:        []string{"curd", "ls", ""},
			expectedOutput: "-h --help -V --version --config -v --verbose -k --keywords-only\n",
		},
		{
			name:           "completion for rm",
			cmdline:        []string{"curd", "rm", ""},
			expectedOutput: "-h --help -V --version --config -v --verbose bar foo\n",
		},
		{
			name:           "completion for get",
			cmdline:        []string{"curd", "get", ""},
			expectedOutput: "-h --help -V --version --config -v --verbose bar foo\n",
		},
		{
			name:           "completion for init",
			cmdline:        []string{"curd", "init", ""},
			expectedOutput: "-h --help -V --version --config -v --verbose --track\n",
		},
		{
			name:           "completion for init --track",
			cmdline:        []string{"curd", "init", "--track", ""},
			expectedOutput: "-h --help -V --version --config -v --verbose\n",
		},
		{
			name:           "completion for save",
			cmdline:        []string{"curd", "save", ""},
			expectedOutput: "-h --help -V --version --config -v --verbose --dir\n",
		},
		{
			name:           "completion for save --dir",
			cmdline:        []string{"curd", "save", "--dir", ""},
			expectedOutput: "-h --help -V --version --config -v --verbose\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			execute.BashCompletionHelper(tc.cmdline, paths)

			w.Close()
			os.Stdout = oldStdout
			out, _ := io.ReadAll(r)

			if string(out) != tc.expectedOutput {
				t.Errorf("Expected output %q, got %q", tc.expectedOutput, string(out))
			}
		})
	}
}

// TestGenerateCompletions_FishIntegration runs the generated fish script under
// a real fish shell in a throwaway XDG_CONFIG_HOME and asks fish what it would
// suggest. This is the only test that exercises the script as fish actually
// loads it; the string assertions above cannot catch a script that parses but
// registers nothing. It is skipped when fish is not installed.
func TestGenerateCompletions_FishIntegration(t *testing.T) {
	fishPath, lookErr := exec.LookPath("fish")
	if lookErr != nil {
		t.Skipf("fish not installed, skipping integration test: %v", lookErr)
	}

	script := captureStdout(t, func() {
		if err := execute.GenerateCompletions("fish"); err != nil {
			t.Fatalf("GenerateCompletions(\"fish\") returned error: %v", err)
		}
	})

	root := t.TempDir()
	binDir := filepath.Join(root, "bin")
	completionsDir := filepath.Join(root, "cfg", "fish", "completions")
	workDir := filepath.Join(root, "work")
	for _, dir := range []string{binDir, completionsDir, workDir, filepath.Join(workDir, "subdir")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("Failed to create %s: %v", dir, err)
		}
	}

	// Stub curd so the test does not depend on an installed binary. It answers
	// the two queries the completion script makes.
	// The generic branch keys off the forwarded command line, so the test also
	// proves the script hands the full token list to `curd completion`.
	stub := "#!/bin/sh\n" +
		"case \"$1\" in\n" +
		"  ls) printf 'alpha  beta  gamma\\n' ;;\n" +
		"  *)\n" +
		"    case \"$*\" in\n" +
		"      *' ls '*|*' ls') printf -- '-k --keywords-only\\n' ;;\n" +
		"      *) printf 'clean ls list save rm remove alpha beta gamma\\n' ;;\n" +
		"    esac ;;\n" +
		"esac\n"
	if err := os.WriteFile(filepath.Join(binDir, "curd"), []byte(stub), 0o755); err != nil {
		t.Fatalf("Failed to write curd stub: %v", err)
	}
	// Fish only autoloads completions for a command that exists, so curr must
	// be present on PATH for its completions to load.
	if err := os.WriteFile(filepath.Join(binDir, "curr"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("Failed to write curr stub: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workDir, "notes.txt"), []byte("file completion probe\n"), 0o644); err != nil {
		t.Fatalf("Failed to write probe file: %v", err)
	}

	// Install the script under both names, as the generated header instructs.
	for _, name := range []string{"curd.fish", "curr.fish"} {
		if err := os.WriteFile(filepath.Join(completionsDir, name), []byte(script), 0o644); err != nil {
			t.Fatalf("Failed to install %s: %v", name, err)
		}
	}

	complete := func(t *testing.T, cmdline string) string {
		t.Helper()
		cmd := exec.Command(fishPath, "-c", "complete -C "+strconv.Quote(cmdline))
		cmd.Dir = workDir
		cmd.Env = append(os.Environ(),
			"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
			"XDG_CONFIG_HOME="+filepath.Join(root, "cfg"),
			"XDG_DATA_HOME="+filepath.Join(root, "data"),
		)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("fish complete -C %q failed: %v\nstderr: %s", cmdline, err, stderr.String())
		}
		return string(out)
	}

	testCases := []struct {
		name    string
		cmdline string
		want    []string
		notWant []string
	}{
		{
			name:    "commands and keywords",
			cmdline: "curd ",
			want:    []string{"clean", "save", "remove", "alpha", "gamma"},
			// -f must suppress fish's default file completion.
			notWant: []string{"notes.txt"},
		},
		{
			name:    "list options",
			cmdline: "curd ls -",
			want:    []string{"-k", "--keywords-only"},
			// --dir belongs to save alone.
			notWant: []string{"--dir"},
		},
		{
			name:    "save offers --dir",
			cmdline: "curd save --",
			want:    []string{"--dir"},
		},
		{
			name:    "config takes a file",
			cmdline: "curd --config ",
			want:    []string{"notes.txt", "subdir/"},
		},
		{
			name:    "dir takes a directory",
			cmdline: "curd save --dir ",
			want:    []string{"subdir/"},
			notWant: []string{"notes.txt"},
		},
		{
			name:    "curr completes keywords",
			cmdline: "curr ",
			want:    []string{"alpha", "beta", "gamma"},
			notWant: []string{"notes.txt"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			out := complete(t, tc.cmdline)
			// complete -C emits one candidate per line, optionally followed by
			// a tab-separated description.
			var got []string
			for _, line := range strings.Split(out, "\n") {
				if candidate := strings.SplitN(line, "\t", 2)[0]; candidate != "" {
					got = append(got, candidate)
				}
			}
			for _, want := range tc.want {
				if !contains(got, want) {
					t.Errorf("complete -C %q missing %q.\nGot: %v", tc.cmdline, want, got)
				}
			}
			for _, notWant := range tc.notWant {
				if contains(got, notWant) {
					t.Errorf("complete -C %q unexpectedly offered %q.\nGot: %v", tc.cmdline, notWant, got)
				}
			}
		})
	}
}

// rm of a keyword that is neither saved nor learned is an error, like get and
// pin, and leaves the config untouched.
func TestExecuteCommand_RemoveUnknownKeyword(t *testing.T) {
	rc := createTempConfigFile(t, map[string]string{"key1": "/p"})
	before, err := os.ReadFile(rc)
	if err != nil {
		t.Fatal(err)
	}
	stamp := time.Now().Add(-time.Hour)
	if err := os.Chtimes(rc, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.NewConfig(rc)
	if err != nil {
		t.Fatal(err)
	}
	err = execute.ExecuteCommand(args.Args{Remove: true, Keyword: "nosuch", ConfigFile: rc}, *cfg)
	if err == nil || !strings.Contains(err.Error(), "nosuch") {
		t.Errorf("rm nosuch: err = %v, want an error naming the keyword", err)
	}
	after, err := os.ReadFile(rc)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(rc)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) || !info.ModTime().Equal(stamp) {
		t.Errorf("rm of an unknown keyword rewrote the config")
	}
}

// Every script generator reports a failed write instead of exiting 0 with a
// truncated script.
func TestScriptGenerators_ReportWriteErrors(t *testing.T) {
	gens := map[string]func() error{
		"completions": func() error { return execute.GenerateCompletions("bash") },
		"hook":        func() error { return execute.GenerateHook("bash") },
		"init":        func() error { return execute.GenerateInit("bash", false) },
	}
	for name, gen := range gens {
		t.Run(name, func(t *testing.T) {
			ro, err := os.Open(os.DevNull) // read-only, so writes fail
			if err != nil {
				t.Fatal(err)
			}
			defer ro.Close()
			old := os.Stdout
			os.Stdout = ro
			err = gen()
			os.Stdout = old
			if err == nil {
				t.Errorf("%s ignored a failed write to stdout", name)
			}
		})
	}
}

// ExecuteCommand handles only config-backed commands; main.run sends init,
// hook and completions to their generators before any config is loaded. A
// command it does not handle is an error, never a silent default lookup.
func TestExecuteCommand_RejectsScriptCommands(t *testing.T) {
	for _, a := range []args.Args{{Hook: true}, {Init: true}, {GenerateCompletions: true}} {
		out := captureStdout(t, func() {
			if err := execute.ExecuteCommand(a, config.Config{Paths: map[string]string{"default": "/d"}}); err == nil {
				t.Errorf("ExecuteCommand(%+v) = nil, want an error", a)
			}
		})
		if out != "" {
			t.Errorf("ExecuteCommand(%+v) printed %q", a, out)
		}
	}
}

// The three script generators accept the same shell names and word their
// errors the same way.
func TestScriptGenerators_ConsistentShellHandling(t *testing.T) {
	gens := map[string]func(string) error{
		"completions": execute.GenerateCompletions,
		"hook":        execute.GenerateHook,
		"init":        func(s string) error { return execute.GenerateInit(s, false) },
	}
	for name, gen := range gens {
		t.Run(name, func(t *testing.T) {
			var err error
			captureStdout(t, func() { err = gen("tcsh") })
			if err == nil || !strings.Contains(err.Error(), `unsupported shell "tcsh" for `+name+": supported shells are ") {
				t.Errorf("unsupported shell error = %v", err)
			}
			t.Setenv("SHELL", "")
			captureStdout(t, func() { err = gen("") })
			if err == nil || !strings.HasPrefix(err.Error(), "could not detect shell for "+name+": set the SHELL environment variable or specify one of ") {
				t.Errorf("undetected shell error = %v", err)
			}
			out := captureStdout(t, func() { err = gen("powershell") })
			pwsh := captureStdout(t, func() { _ = gen("pwsh") })
			if out != pwsh {
				t.Errorf("powershell and pwsh differ: %q vs %q", out, pwsh)
			}
		})
	}
}

// Completion knows every curd command, including completions, and offers
// no keywords once a command that takes none has been typed.
func TestBashCompletionHelper_KnowsEveryCommand(t *testing.T) {
	paths := map[string]string{"proj": "/p"}
	out := captureStdout(t, func() { execute.BashCompletionHelper([]string{"curd", "curd"}, paths) })
	for _, w := range []string{"clean", "completions", "get", "hook", "init", "learn", "list", "ls", "pin", "remove", "rm", "save", "proj"} {
		if !contains(strings.Fields(out), w) {
			t.Errorf("completion missing %q: %q", w, out)
		}
	}
	out = captureStdout(t, func() { execute.BashCompletionHelper([]string{"curd", "curd", "completions"}, paths) })
	if contains(strings.Fields(out), "proj") || contains(strings.Fields(out), "save") {
		t.Errorf("after completions, got %q; want no keywords or commands", out)
	}
}

// Keywords are quoted in every error that names one, as invalid-keyword
// errors already are, so an odd keyword reads unambiguously.
func TestKeywordErrorsQuoteTheKeyword(t *testing.T) {
	rc := createTempConfigFile(t, map[string]string{"saved": "/s"})
	for _, a := range []args.Args{
		{Read: true, Keyword: "no such"},
		{Remove: true, Keyword: "no such"},
		{Pin: true, Keyword: "no such"},
		{Pin: true, Keyword: "saved"},
	} {
		a.ConfigFile = rc
		cfg, err := config.NewConfig(rc)
		if err != nil {
			t.Fatal(err)
		}
		err = execute.ExecuteCommand(a, *cfg)
		if err == nil || !strings.HasPrefix(err.Error(), strconv.Quote(a.Keyword)+" ") {
			t.Errorf("%+v: err = %v, want it to start with the quoted keyword", a, err)
		}
	}
}

// Completion scripts run curd as `command curd`, as the init scripts do, so
// a shell function or alias named curd can't intercept them.
func TestCompletionScriptsBypassFunctions(t *testing.T) {
	call := regexp.MustCompile(`\bcurd (completion|ls)\b`)
	for _, shell := range []string{"bash", "fish", "zsh"} {
		out := captureStdout(t, func() {
			if err := execute.GenerateCompletions(shell); err != nil {
				t.Fatal(err)
			}
		})
		calls := 0
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "#") {
				continue
			}
			for _, m := range call.FindAllStringSubmatchIndex(line, -1) {
				calls++
				if !strings.HasSuffix(line[:m[0]], "command ") {
					t.Errorf("%s completion calls bare curd: %q", shell, strings.TrimSpace(line))
				}
			}
		}
		if calls == 0 {
			t.Errorf("%s completion: found no curd calls to check", shell)
		}
	}
}
