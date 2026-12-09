package execute

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// detectShell returns the base name of the shell referenced by the SHELL
// environment variable (e.g. "/usr/bin/fish" -> "fish"). It returns an empty
// string when SHELL is not set.
func detectShell() string {
	sh := os.Getenv("SHELL")
	if sh == "" {
		return ""
	}
	return filepath.Base(sh)
}

// writeShellScript prints the script cmd generates for shell, which is
// detected from SHELL when empty; "powershell" is accepted for "pwsh".
// hint is appended to the unsupported-shell error. It returns the shell
// name it resolved to.
func writeShellScript(cmd, shell string, scripts map[string]string, hint string) (string, error) {
	if shell == "" {
		shell = detectShell()
	}
	var names []string
	for name := range scripts {
		names = append(names, name)
	}
	sort.Strings(names)
	supported := strings.Join(names, ", ")
	if shell == "" {
		return "", fmt.Errorf("could not detect shell for %s: set the SHELL environment variable or specify one of %s", cmd, supported)
	}
	name := shell
	if name == "powershell" {
		name = "pwsh"
	}
	script, ok := scripts[name]
	if !ok {
		return "", fmt.Errorf("unsupported shell %q for %s: supported shells are %s%s", shell, cmd, supported, hint)
	}
	if _, err := io.WriteString(os.Stdout, script); err != nil {
		return "", err
	}
	return name, nil
}
