package history

import (
	"reflect"
	"testing"
)

func TestSplitWords(t *testing.T) {
	cases := []struct {
		in   string
		want [][]Word
	}{
		{`cd /a`, [][]Word{{{Text: "cd"}, {Text: "/a"}}}},
		{`cd "/a b" && make; ls|wc`, [][]Word{
			{{Text: "cd"}, {Text: "/a b"}},
			{{Text: "make"}},
			{{Text: "ls"}},
			{{Text: "wc"}},
		}},
		{`cd '/a $x' || cd /a\ b`, [][]Word{
			{{Text: "cd"}, {Text: "/a $x"}},
			{{Text: "cd"}, {Text: "/a b"}},
		}},
		{`cd ~/src`, [][]Word{{{Text: "cd"}, {Text: "~/src", Tilde: true}}}},
		{`cd "~/src"`, [][]Word{{{Text: "cd"}, {Text: "~/src"}}}},
		{`cd $HOME/src`, [][]Word{{{Text: "cd"}, {Text: "/src", Home: true}}}},
		{`cd "${HOME}/a b"`, [][]Word{{{Text: "cd"}, {Text: "/a b", Home: true}}}},
		{`cd $PROJ/src`, [][]Word{{{Text: "cd"}, {Text: "$PROJ/src", Dynamic: true}}}},
		{"cd `pwd`/x", [][]Word{{{Text: "cd"}, {Text: "`pwd`/x", Dynamic: true}}}},
		{`cd $(git root)`, [][]Word{{{Text: "cd"}, {Text: "$(git", Dynamic: true}, {Text: "root)"}}}},
		{`cd $HOMEDIR`, [][]Word{{{Text: "cd"}, {Text: "$HOMEDIR", Dynamic: true}}}},
		{`cd /a/$HOME`, [][]Word{{{Text: "cd"}, {Text: "/a/$HOME", Dynamic: true}}}},
		{"cd /a\ncd /b", [][]Word{{{Text: "cd"}, {Text: "/a"}}, {{Text: "cd"}, {Text: "/b"}}}},
		{`sleep 1 & cd /a`, [][]Word{{{Text: "sleep"}, {Text: "1"}}, {{Text: "cd"}, {Text: "/a"}}}},
	}
	for _, tc := range cases {
		got := splitWords(tc.in, dialectPOSIX)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("splitWords(%q)\n got %#v\nwant %#v", tc.in, got, tc.want)
		}
	}
}

func TestSplitWords_PowerShellKeepsBackslash(t *testing.T) {
	got := splitWords(`cd C:\Users\u\src; sl "D:\a b"`, dialectPowerShell)
	want := [][]Word{
		{{Text: "cd"}, {Text: `C:\Users\u\src`}},
		{{Text: "sl"}, {Text: `D:\a b`}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v\nwant %#v", got, want)
	}
}

// fakeFS treats every listed path as an existing directory.
func fakeFS(dirs ...string) func(string) bool {
	set := map[string]bool{}
	for _, d := range dirs {
		set[d] = true
	}
	return func(p string) bool { return set[p] }
}

func dirs(vs []Visit) []string {
	var out []string
	for _, v := range vs {
		out = append(out, v.Dir)
	}
	return out
}

func TestResolver_Absolute(t *testing.T) {
	r := Resolver{Home: "/h", IsDir: fakeFS("/a", "/h/src", "/h/a b", "/b")}
	cmds := []Command{
		{Text: "cd /a", When: ts(1)},
		{Text: "cd ~/src"},
		{Text: `cd "$HOME/a b"`},
		{Text: "pushd /b"},
		{Text: "builtin cd -P /a"},
		{Text: "cd -- /b"},
		{Text: "ls /a"},
	}
	got := r.Visits(cmds, FormatBash)
	want := []Visit{
		{Dir: "/a", When: ts(1), Weight: 1},
		{Dir: "/h/src", Weight: 1},
		{Dir: "/h/a b", Weight: 1},
		{Dir: "/b", Weight: 1},
		{Dir: "/a", Weight: 1},
		{Dir: "/b", Weight: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v\nwant %#v", got, want)
	}
}

func TestResolver_RelativeReplay(t *testing.T) {
	r := Resolver{Home: "/h", IsDir: fakeFS("/p", "/p/src", "/p/src/pkg", "/p/docs", "/h", "/h/notes")}
	cmds := []Command{
		{Text: "cd src"},        // cwd unknown: skipped
		{Text: "cd /p"},         // absolute
		{Text: "cd src"},        // /p/src at half weight
		{Text: "cd pkg"},        // /p/src/pkg
		{Text: "cd ../../docs"}, // /p/docs
		{Text: "cd missing"},    // does not exist: shell would fail, cwd unchanged
		{Text: "cd ."},          // stays in /p/docs
		{Text: "cd -"},          // unknown afterwards
		{Text: "cd src"},        // skipped
		{Text: "cd"},            // home
		{Text: "cd notes"},      // /h/notes
		{Text: "cd $X"},         // dynamic: unknown afterwards
		{Text: "cd notes"},      // skipped
	}
	got := r.Visits(cmds, FormatBash)
	want := []Visit{
		{Dir: "/p", Weight: 1},
		{Dir: "/p/src", Weight: RelativeWeight},
		{Dir: "/p/src/pkg", Weight: RelativeWeight},
		{Dir: "/p/docs", Weight: RelativeWeight},
		{Dir: "/p/docs", Weight: RelativeWeight},
		{Dir: "/h", Weight: 1},
		{Dir: "/h/notes", Weight: RelativeWeight},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v\nwant %#v", got, want)
	}
}

func TestResolver_NonexistentAbsoluteKeepsCwd(t *testing.T) {
	r := Resolver{Home: "/h", IsDir: fakeFS("/p", "/p/src")}
	got := dirs(r.Visits([]Command{{Text: "cd /p"}, {Text: "cd /gone"}, {Text: "cd src"}}, FormatBash))
	if !reflect.DeepEqual(got, []string{"/p", "/p/src"}) {
		t.Fatalf("got %q", got)
	}
}

func TestResolver_Curr(t *testing.T) {
	kw := map[string]string{"proj": "/p", "default": "/d"}
	r := Resolver{
		Home:    "/h",
		IsDir:   fakeFS("/p", "/d", "/p/src"),
		Keyword: func(k string) (string, bool) { p, ok := kw[k]; return p, ok },
	}
	got := dirs(r.Visits([]Command{{Text: "curr proj"}, {Text: "cd src"}, {Text: "curr"}, {Text: "curr nope"}}, FormatBash))
	if !reflect.DeepEqual(got, []string{"/p", "/p/src", "/d"}) {
		t.Fatalf("got %q", got)
	}
}

func TestResolver_PowerShell(t *testing.T) {
	r := Resolver{Home: "/h", IsDir: fakeFS("/a", "/b", "/c", "/h/x")}
	cmds := []Command{
		{Text: "Set-Location /a"},
		{Text: "sl -Path /b"},
		{Text: "PUSH-LOCATION -LiteralPath /c"},
		{Text: "cd ~/x"},
		{Text: "Get-ChildItem /a"},
	}
	got := dirs(r.Visits(cmds, FormatPowerShell))
	if !reflect.DeepEqual(got, []string{"/a", "/b", "/c", "/h/x"}) {
		t.Fatalf("got %q", got)
	}
}

func TestResolver_CleansPaths(t *testing.T) {
	r := Resolver{Home: "/h", IsDir: fakeFS("/a/b")}
	got := dirs(r.Visits([]Command{{Text: "cd /a//b/"}, {Text: "cd /a/c/../b"}}, FormatBash))
	if !reflect.DeepEqual(got, []string{"/a/b", "/a/b"}) {
		t.Fatalf("got %q", got)
	}
}
