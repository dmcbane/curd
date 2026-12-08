package learn

import (
	"reflect"
	"testing"
)

func TestSanitize(t *testing.T) {
	cases := map[string]string{
		"api-server":  "api-server",
		"My Project":  "my-project",
		"--weird--":   "weird",
		"a..b":        "a..b",
		".config":     "config",
		"Ünïcode":     "n-code",
		"!!!":         "dir",
		"under_score": "under_score",
	}
	for in, want := range cases {
		if got := sanitize(in); got != want {
			t.Errorf("sanitize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAssignKeywords(t *testing.T) {
	taken := map[string]bool{"proj": true} // saved keyword
	previous := map[string]string{         // learned last time: keyword -> path
		"myapi":   "/w/old/api",
		"proj":    "/x/proj", // now shadowed by a saved keyword: must be renamed
		"default": "/x/def",  // reserved: must be renamed
	}
	dirs := []string{
		"/w/old/api", // sticky: keeps myapi
		"/a/api",     // api
		"/b/api",     // b-api
		"/c/b/api",   // b-api taken -> api-2
		"/x/proj",    // proj is saved -> x-proj
		"/x/ls",      // ls is reserved -> x-ls
		"/x/def",     // previous keyword reserved -> def
	}
	got := assignKeywords(dirs, previous, taken)
	want := map[string]string{
		"myapi":  "/w/old/api",
		"api":    "/a/api",
		"b-api":  "/b/api",
		"api-2":  "/c/b/api",
		"x-proj": "/x/proj",
		"x-ls":   "/x/ls",
		"def":    "/x/def",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
}

func TestAssignKeywords_RootLevelDir(t *testing.T) {
	got := assignKeywords([]string{"/srv", "/data/srv"}, nil, map[string]bool{})
	want := map[string]string{"srv": "/srv", "data-srv": "/data/srv"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestReserved_IncludesGetAndInit(t *testing.T) {
	for _, w := range []string{"get", "init"} {
		if !Reserved[w] {
			t.Errorf("%q must be reserved: bare `curd %s` runs the command", w, w)
		}
	}
}
