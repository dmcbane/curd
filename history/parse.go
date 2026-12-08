package history

import (
	"bufio"
	"errors"
	"io"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// eachLine calls fn for every line of r with the line terminator (\n or
// \r\n) removed. Unlike bufio.Scanner it has no line-length limit, so one
// enormous pasted command cannot make a whole history file unreadable.
func eachLine(r io.Reader, fn func(lineNo int, line string)) error {
	br := bufio.NewReader(r)
	for n := 1; ; n++ {
		line, err := br.ReadString('\n')
		if line != "" {
			line = strings.TrimSuffix(line, "\n")
			line = strings.TrimSuffix(line, "\r")
			fn(n, line)
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

var bashTimestamp = regexp.MustCompile(`^#([0-9]+)$`)

// ParseBash reads a bash history file. When HISTTIMEFORMAT is set, bash
// writes a "#<epoch>" line before each command; those set the command's time.
func ParseBash(r io.Reader) ([]Command, error) {
	var cmds []Command
	var pending time.Time
	err := eachLine(r, func(_ int, line string) {
		if m := bashTimestamp.FindStringSubmatch(line); m != nil {
			if sec, err := strconv.ParseInt(m[1], 10, 64); err == nil {
				pending = time.Unix(sec, 0).UTC()
				return
			}
		}
		if strings.TrimSpace(line) == "" {
			return
		}
		cmds = append(cmds, Command{Text: line, When: pending})
		pending = time.Time{}
	})
	return cmds, err
}

var zshExtended = regexp.MustCompile(`^: ([0-9]+):[0-9]+;(.*)$`)

// unmetafy undoes zsh's history encoding: bytes in the meta range are
// written as 0x83 followed by the byte XOR 0x20.
func unmetafy(s string) string {
	if !strings.Contains(s, "\x83") {
		return s
	}
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == 0x83 && i+1 < len(s) {
			i++
			b = append(b, s[i]^0x20)
			continue
		}
		b = append(b, s[i])
	}
	return string(b)
}

// ParseZsh reads a zsh history file in either plain or EXTENDED_HISTORY
// (": <epoch>:<duration>;<command>") format. Multi-line commands are stored
// with each embedded newline escaped by a trailing backslash.
func ParseZsh(r io.Reader) ([]Command, error) {
	var cmds []Command
	continuing := false
	err := eachLine(r, func(_ int, line string) {
		line = unmetafy(line)
		if continuing {
			last := &cmds[len(cmds)-1]
			last.Text += "\n" + line
		} else {
			cmd := Command{Text: line}
			if m := zshExtended.FindStringSubmatch(line); m != nil {
				if sec, err := strconv.ParseInt(m[1], 10, 64); err == nil {
					cmd = Command{Text: m[2], When: time.Unix(sec, 0).UTC()}
				}
			}
			cmds = append(cmds, cmd)
		}
		last := &cmds[len(cmds)-1]
		continuing = strings.HasSuffix(last.Text, `\`)
		if continuing {
			last.Text = strings.TrimSuffix(last.Text, `\`)
		}
	})
	return cmds, err
}

// unescapeFish reverses fish's history escaping of backslash and newline.
func unescapeFish(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'n':
				b.WriteByte('\n')
				i++
				continue
			case '\\':
				b.WriteByte('\\')
				i++
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// ParseFish reads fish's YAML-like history file:
//
//   - cmd: cd /some/where
//     when: 1700000000
//     paths:
//   - /some/where
func ParseFish(r io.Reader) ([]Command, error) {
	var cmds []Command
	err := eachLine(r, func(_ int, line string) {
		if strings.HasPrefix(line, "- cmd: ") {
			cmds = append(cmds, Command{Text: unescapeFish(strings.TrimPrefix(line, "- cmd: "))})
			return
		}
		if strings.HasPrefix(line, "  when: ") && len(cmds) > 0 {
			rest := strings.TrimPrefix(line, "  when: ")
			if sec, err := strconv.ParseInt(strings.TrimSpace(rest), 10, 64); err == nil {
				cmds[len(cmds)-1].When = time.Unix(sec, 0).UTC()
			}
		}
	})
	return cmds, err
}

// ParsePowerShell reads PSReadLine's ConsoleHost_history.txt. A line ending
// in a backtick continues on the next line.
func ParsePowerShell(r io.Reader) ([]Command, error) {
	var cmds []Command
	continuing := false
	err := eachLine(r, func(_ int, line string) {
		if continuing {
			cmds[len(cmds)-1].Text += "\n" + line
		} else {
			if strings.TrimSpace(line) == "" {
				return
			}
			cmds = append(cmds, Command{Text: line})
		}
		last := &cmds[len(cmds)-1]
		continuing = strings.HasSuffix(last.Text, "`")
		if continuing {
			last.Text = strings.TrimSuffix(last.Text, "`")
		}
	})
	return cmds, err
}

// ParseVisitsLog reads the "<epoch>\t<absolute path>" log written by the
// `curd hook` shell snippets. Malformed lines are not fatal, since one torn
// or hand-edited line must not disable learning, but their line numbers
// are returned so the caller can report them.
func ParseVisitsLog(r io.Reader) (visits []Visit, badLines []int, err error) {
	err = eachLine(r, func(n int, line string) {
		if line == "" {
			return
		}
		epoch, dir, ok := strings.Cut(line, "\t")
		sec, perr := strconv.ParseInt(epoch, 10, 64)
		if !ok || perr != nil || !filepath.IsAbs(dir) {
			badLines = append(badLines, n)
			return
		}
		visits = append(visits, Visit{Dir: filepath.Clean(dir), When: time.Unix(sec, 0).UTC(), Weight: 1})
	})
	return visits, badLines, err
}

// ParseCommands reads a shell history file of the given format.
func ParseCommands(r io.Reader, f Format) ([]Command, error) {
	switch f {
	case FormatBash:
		return ParseBash(r)
	case FormatZsh:
		return ParseZsh(r)
	case FormatFish:
		return ParseFish(r)
	case FormatPowerShell:
		return ParsePowerShell(r)
	}
	return nil, errors.New("ParseCommands: format " + f.String() + " is not a command history")
}
