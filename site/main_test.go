package main

import (
	"cmp"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestBuildTwice(t *testing.T) {
	folder := t.TempDir()
	for range 2 {
		if err := build("..", folder); err != nil {
			t.Fatal(err)
		}
	}
	for file, want := range map[string]string{"index.html": "watch?v=oUxt3qG3QvE&amp;t=740s", "dogtag.html": "--staged", "sitemap.xml": "dogtag.html", "fonts/Inter-Regular.woff2": "", "style.css": ""} {
		text, err := os.ReadFile(filepath.Join(folder, file))
		if err != nil || !strings.Contains(string(text), want) {
			t.Errorf("%s: want %q in it, got %v", file, want, err)
		}
	}
}

func TestBuildKeepsItsSources(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "site", "dogtag.html")
	if err := os.Mkdir(filepath.Dir(source), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("source"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, folder := range []string{"/site", "/missing/../site", "/site/."} {
		if err := build(root, root+folder); err == nil || !strings.Contains(err.Error(), "sources") {
			t.Errorf("%s: want a refusal, got %v", folder, err)
		}
	}
	if text, err := os.ReadFile(source); err != nil || string(text) != "source" {
		t.Errorf("the source is now %q, %v", text, err)
	}
}

func TestEveryLinkLeadsSomewhere(t *testing.T) {
	folder := t.TempDir()
	if err := build("..", folder); err != nil {
		t.Fatal(err)
	}
	links := regexp.MustCompile(`href="([^":#]*)(?:#([^"]*))?"`)
	for _, file := range []string{"index.html", "dogtag.html"} {
		text, err := os.ReadFile(filepath.Join(folder, file))
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range links.FindAllStringSubmatch(string(text), -1) {
			target, err := os.ReadFile(filepath.Join(folder, cmp.Or(link[1], file)))
			if err != nil || link[2] != "" && !strings.Contains(string(target), `id="`+link[2]+`"`) {
				t.Errorf("%s: %s leads nowhere", file, link[0])
			}
		}
	}
}

func TestEachPageHasItsSharePicture(t *testing.T) {
	folder := t.TempDir()
	if err := build("..", folder); err != nil {
		t.Fatal(err)
	}
	for file, picture := range map[string]string{"index.html": "og-home.png", "dogtag.html": "og-dogtag.png"} {
		text, err := os.ReadFile(filepath.Join(folder, file))
		if err != nil || !strings.Contains(string(text), `<meta property="og:image" content="`+address+picture+`">`) {
			t.Errorf("%s does not name %s, %v", file, picture, err)
		}
		opened, err := os.Open(filepath.Join(folder, picture))
		if err != nil {
			t.Fatal(err)
		}
		size, err := png.DecodeConfig(opened)
		opened.Close()
		if err != nil || size.Width != 1200 || size.Height != 630 {
			t.Errorf("%s is %d by %d, %v", picture, size.Width, size.Height, err)
		}
	}
}

func TestLabelNamesEachCell(t *testing.T) {
	got := label("<table><thead><tr><th>File</th><th align=\"left\">Says</th></tr></thead><tbody><tr><td>a.go</td><td>Plain</td></tr></tbody></table>")
	want := "<table><thead><tr><th>File</th><th align=\"left\">Says</th></tr></thead><tbody><tr><td data-label=\"File\">a.go</td><td data-label=\"Says\">Plain</td></tr></tbody></table>"
	if got != want {
		t.Errorf("want %s, got %s", want, got)
	}
}
