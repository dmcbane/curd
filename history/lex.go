package history

import "strings"

// Word is one shell word after quote removal.
type Word struct {
	Text string
	// Tilde is set when the word began with an unquoted "~", which the
	// shell would have expanded.
	Tilde bool
	// Home is set when the word began with $HOME or ${HOME}; Text is what
	// followed it.
	Home bool
	// Dynamic is set when the word contains any other expansion ($VAR,
	// $(...), backticks) whose value the history cannot tell us.
	Dynamic bool
}

type dialect int

const (
	dialectPOSIX dialect = iota
	dialectPowerShell
)

func isIdentByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// homeRef reports whether s (positioned just after a '$') begins a
// reference to HOME, and how many bytes of s that reference spans.
func homeRef(s string) (int, bool) {
	if strings.HasPrefix(s, "{HOME}") {
		return len("{HOME}"), true
	}
	if strings.HasPrefix(s, "HOME") && (len(s) == 4 || !isIdentByte(s[4])) {
		return len("HOME"), true
	}
	return 0, false
}

// splitWords splits a command line into segments (separated by ;, &, |,
// &&, || or newlines), each a list of words. It understands enough quoting
// to recover cd targets, not the full shell grammar.
func splitWords(s string, d dialect) [][]Word {
	var segments [][]Word
	var words []Word
	var cur strings.Builder
	var w Word
	started := false

	escape := byte('\\')
	if d == dialectPowerShell {
		escape = '`'
	}

	endWord := func() {
		if started {
			w.Text = cur.String()
			words = append(words, w)
		}
		cur.Reset()
		w = Word{}
		started = false
	}
	endSegment := func() {
		endWord()
		if len(words) > 0 {
			segments = append(segments, words)
		}
		words = nil
	}
	atWordStart := func() bool { return cur.Len() == 0 && !w.Home && !w.Tilde }
	// dollar handles a '$' at s[i] and returns the index of the last byte
	// consumed.
	dollar := func(i int) int {
		if atWordStart() {
			if n, ok := homeRef(s[i+1:]); ok {
				w.Home = true
				started = true
				return i + n
			}
		}
		w.Dynamic = true
		started = true
		cur.WriteByte('$')
		return i
	}

	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == ' ' || c == '\t':
			endWord()
		case c == '\n' || c == ';' || c == '&' || c == '|':
			endSegment()
		case c == escape:
			if i+1 < len(s) {
				i++
				if s[i] != '\n' {
					cur.WriteByte(s[i])
					started = true
				}
			}
		case c == '\'':
			started = true
			end := strings.IndexByte(s[i+1:], '\'')
			if end < 0 {
				cur.WriteString(s[i+1:])
				i = len(s)
			} else {
				cur.WriteString(s[i+1 : i+1+end])
				i += end + 1
			}
		case c == '"':
			started = true
			for i++; i < len(s) && s[i] != '"'; i++ {
				switch {
				case s[i] == escape && i+1 < len(s):
					i++
					cur.WriteByte(s[i])
				case s[i] == '$':
					i = dollar(i)
				case s[i] == '`' && d == dialectPOSIX:
					w.Dynamic = true
					cur.WriteByte('`')
				default:
					cur.WriteByte(s[i])
				}
			}
		case c == '~' && atWordStart() && !started:
			w.Tilde = true
			started = true
			cur.WriteByte('~')
		case c == '$':
			i = dollar(i)
		case c == '`':
			w.Dynamic = true
			started = true
			cur.WriteByte('`')
		default:
			cur.WriteByte(c)
			started = true
		}
	}
	endSegment()
	return segments
}
