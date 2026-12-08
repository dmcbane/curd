package history

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func ts(sec int64) time.Time { return time.Unix(sec, 0).UTC() }

func texts(cmds []Command) []string {
	var out []string
	for _, c := range cmds {
		out = append(out, c.Text)
	}
	return out
}

func TestParseBash(t *testing.T) {
	in := "cd /a\n#1700000000\ncd /b\nls\n#1700000100\n#1700000200\ncd /c\n"
	cmds, err := ParseBash(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := []Command{
		{Text: "cd /a"},
		{Text: "cd /b", When: ts(1700000000)},
		{Text: "ls"},
		{Text: "cd /c", When: ts(1700000200)},
	}
	if !reflect.DeepEqual(cmds, want) {
		t.Fatalf("got %#v\nwant %#v", cmds, want)
	}
}

func TestParseBash_NoTrailingNewline(t *testing.T) {
	cmds, err := ParseBash(strings.NewReader("cd /a\ncd /b"))
	if err != nil {
		t.Fatal(err)
	}
	if got := texts(cmds); !reflect.DeepEqual(got, []string{"cd /a", "cd /b"}) {
		t.Fatalf("got %q", got)
	}
}

func TestParseZsh(t *testing.T) {
	in := ": 1700000000:0;cd /a\n" +
		"plain command\n" +
		": 1700000100:3;echo one \\\n" +
		"two\n" +
		": 1700000200:0;cd /b\n"
	cmds, err := ParseZsh(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := []Command{
		{Text: "cd /a", When: ts(1700000000)},
		{Text: "plain command"},
		{Text: "echo one \ntwo", When: ts(1700000100)},
		{Text: "cd /b", When: ts(1700000200)},
	}
	if !reflect.DeepEqual(cmds, want) {
		t.Fatalf("got %#v\nwant %#v", cmds, want)
	}
}

func TestParseZsh_Unmetafy(t *testing.T) {
	// zsh "metafies" bytes >= 0x83: it writes 0x83 followed by byte^0x20.
	// "é" is 0xC3 0xA9; 0xC3 is written as 0x83 0xE3, 0xA9 as 0x83 0x89.
	in := ": 1700000000:0;cd /caf\x83\xe3\x83\x89\n"
	cmds, err := ParseZsh(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(cmds) != 1 || cmds[0].Text != "cd /café" {
		t.Fatalf("got %q", texts(cmds))
	}
}

func TestParseFish(t *testing.T) {
	in := "- cmd: cd /a\n" +
		"  when: 1700000000\n" +
		"- cmd: echo a\\nb \\\\ c\n" +
		"  when: 1700000100\n" +
		"  paths:\n" +
		"    - /x\n" +
		"- cmd: cd /b\n"
	cmds, err := ParseFish(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := []Command{
		{Text: "cd /a", When: ts(1700000000)},
		{Text: "echo a\nb \\ c", When: ts(1700000100)},
		{Text: "cd /b"},
	}
	if !reflect.DeepEqual(cmds, want) {
		t.Fatalf("got %#v\nwant %#v", cmds, want)
	}
}

func TestParsePowerShell(t *testing.T) {
	in := "cd C:\\a\r\nGet-ChildItem `\r\n  -Recurse\r\nSet-Location /b\r\n"
	cmds, err := ParsePowerShell(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"cd C:\\a", "Get-ChildItem \n  -Recurse", "Set-Location /b"}
	if got := texts(cmds); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestParseVisitsLog(t *testing.T) {
	in := "1700000000\t/a\n" +
		"garbage line\n" +
		"1700000100\t/b c\n" +
		"\n" +
		"notanumber\t/d\n" +
		"1700000200\trelative/path\n"
	visits, bad, err := ParseVisitsLog(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := []Visit{
		{Dir: "/a", When: ts(1700000000), Weight: 1},
		{Dir: "/b c", When: ts(1700000100), Weight: 1},
	}
	if !reflect.DeepEqual(visits, want) {
		t.Fatalf("got %#v\nwant %#v", visits, want)
	}
	if !reflect.DeepEqual(bad, []int{2, 5, 6}) {
		t.Fatalf("bad lines = %v, want [2 5 6]", bad)
	}
}

func TestFormatForPath(t *testing.T) {
	cases := map[string]struct {
		path   string
		format Format
	}{
		"/h/.bash_history":                      {"/h/.bash_history", FormatBash},
		"/h/.zsh_history":                       {"/h/.zsh_history", FormatZsh},
		"/h/.histfile":                          {"/h/.histfile", FormatZsh},
		"/h/.local/share/fish/fish_history":     {"/h/.local/share/fish/fish_history", FormatFish},
		"/h/PSReadLine/ConsoleHost_history.txt": {"/h/PSReadLine/ConsoleHost_history.txt", FormatPowerShell},
		"/h/.local/state/curd/visits":           {"/h/.local/state/curd/visits", FormatVisits},
		"/h/other":                              {"/h/other", FormatBash},
		"zsh:/h/other":                          {"/h/other", FormatZsh},
		"fish:/h/x":                             {"/h/x", FormatFish},
		"pwsh:C:\\h\\x":                         {"C:\\h\\x", FormatPowerShell},
		"visits:/v":                             {"/v", FormatVisits},
		"bash:/h/.zsh_history":                  {"/h/.zsh_history", FormatBash},
		"C:\\Users\\u\\history":                 {"C:\\Users\\u\\history", FormatBash},
	}
	for spec, want := range cases {
		path, format := FormatForPath(spec)
		if path != want.path || format != want.format {
			t.Errorf("FormatForPath(%q) = %q,%v; want %q,%v", spec, path, format, want.path, want.format)
		}
	}
}
