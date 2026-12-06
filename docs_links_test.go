package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// linkPattern matches relative links to site pages in markdown ](page.html)
// and HTML href="page.html" form, capturing the page name.
var linkPattern = regexp.MustCompile(`(?:\]\(|href=")([A-Za-z0-9_-]+)\.html`)

// TestDocsLinksResolve checks that every relative .html link in the GitHub
// Pages site points to a page that exists (as .md or .html source).
func TestDocsLinksResolve(t *testing.T) {
	var sources []string
	for _, pattern := range []string{"docs/*.md", "docs/*.html", "docs/_includes/*.html", "docs/_layouts/*.html"} {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatalf("glob %s: %v", pattern, err)
		}
		sources = append(sources, matches...)
	}
	if len(sources) == 0 {
		t.Fatal("no docs sources found; test would check nothing")
	}

	checked := 0
	for _, src := range sources {
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatalf("read %s: %v", src, err)
		}
		for _, m := range linkPattern.FindAllStringSubmatch(string(data), -1) {
			page := m[1]
			checked++
			if !pageExists(t, page) {
				t.Errorf("%s links to %s.html, but neither docs/%s.md nor docs/%s.html exists", src, page, page, page)
			}
		}
	}
	if checked == 0 {
		t.Fatal("found no internal links; link pattern is probably wrong")
	}
}

func pageExists(t *testing.T, page string) bool {
	t.Helper()
	for _, ext := range []string{".md", ".html"} {
		_, err := os.Stat(filepath.Join("docs", page+ext))
		if err == nil {
			return true
		}
		if !os.IsNotExist(err) {
			t.Fatalf("stat docs/%s%s: %v", page, ext, err)
		}
	}
	return false
}

// Guard against the pattern silently matching external URLs.
func TestLinkPatternIgnoresExternal(t *testing.T) {
	got := linkPattern.FindAllStringSubmatch(`[x](https://example.com/a.html) href="index.html"`, -1)
	if len(got) != 1 || !strings.EqualFold(got[0][1], "index") {
		t.Fatalf("unexpected matches: %v", got)
	}
}
