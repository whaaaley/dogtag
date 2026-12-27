// Command site writes the website of Conventional Files into a folder, site/dist unless one is named. The pages also open from there without a server.
package main

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

//go:embed page.html dogtag.html style.css og-home.png og-dogtag.png fonts
var files embed.FS

type page struct {
	Title, Description, Address, Version string
	// The picture a link to the page shows, drawn by scripts/share.sh, and its words.
	Picture, PictureText string
	Home                 bool
	Text                 template.HTML
}

const address = "https://whaaaley.github.io/dogtag/"

func main() {
	folder := "site/dist"
	if len(os.Args) > 1 {
		folder = os.Args[1]
	}
	if err := build(".", folder); err != nil {
		fmt.Fprintln(os.Stderr, "site:", err)
		os.Exit(1)
	}
}

// build reads the project at root and writes the site into folder.
func build(root, folder string) error {
	folder = filepath.Clean(folder)
	// The pages have the names of their sources, so building into the sources would overwrite them.
	source, err := os.Stat(filepath.Join(root, "site"))
	if err != nil {
		return err
	}
	if target, err := os.Stat(folder); err == nil && os.SameFile(source, target) {
		return fmt.Errorf("%s holds the website's sources, so name another folder", folder)
	}
	layout, err := template.ParseFS(files, "page.html")
	if err != nil {
		return err
	}
	text, err := os.ReadFile(filepath.Join(root, "docs", "specification.md"))
	if err != nil {
		return err
	}
	specification, err := write(text)
	if err != nil {
		return err
	}
	specification, version, err := home(specification)
	if err != nil {
		return err
	}
	dogtag, err := files.ReadFile("dogtag.html")
	if err != nil {
		return err
	}
	if err := copyFiles(folder); err != nil {
		return err
	}
	for file, p := range map[string]page{
		"index.html": {
			Title: "Conventional Files: file names that say what a file is", Address: address, Home: true,
			Description: "Conventional Files is a light convention for file names, like Conventional Commits for commit messages. The specification, with every tag and its meaning.",
			Picture:     address + "og-home.png",
			PictureText: "Conventional Files: a file's name says what the file is, before anyone opens it. The name read_hot_edge.go, taken apart.",
			Text:        template.HTML(specification),
		},
		"dogtag.html": {
			Title: "Dogtag: check file names against Conventional Files", Address: address + "dogtag.html",
			Description: "Dogtag checks file names against Conventional Files. How to install it, run it, check every commit, add tags of your own and use canon beside it.",
			Picture:     address + "og-dogtag.png",
			PictureText: "dogtag (n.): a small metal tag worn around the neck that says who the wearer is. Checks file names against Conventional Files.",
			Text:        template.HTML(dogtag),
		},
	} {
		p.Version = version
		var out bytes.Buffer
		if err := layout.Execute(&out, p); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(folder, file), []byte(label(out.String())), 0o644); err != nil {
			return err
		}
	}
	for _, name := range []string{"dogtag-header.svg", "dogtag-header-light.svg"} {
		logo, err := os.ReadFile(filepath.Join(root, "assets", name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(folder, name), logo, 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(folder, "sitemap.xml"), fmt.Appendf(nil, `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>%s</loc></url><url><loc>%sdogtag.html</loc></url></urlset>
`, address, address), 0o644)
}

var title = regexp.MustCompile(`^<h1[^>]*>Conventional Files ([0-9.]+)</h1>\n`)

// home fits the specification below the top of the home page: that has the title and has said what Conventional Commits is to it, the version goes to the specification's heading, and the list of tags gets a short address.
func home(specification string) (text, version string, err error) {
	head := title.FindStringSubmatch(specification)
	if head == nil {
		return "", "", errors.New("the specification does not begin with its title and version")
	}
	text, version = specification[len(head[0]):], head[1]
	for _, change := range [][2]string{
		{`<p>It is for file names what <a href="https://www.conventionalcommits.org">Conventional Commits</a> is for commit messages.</p>` + "\n", ""},
		{`id="tags-for-every-language"`, `id="tags"`},
		{`<h2 id="specification">Specification</h2>`, `<h2 id="specification">Specification ` + version + `</h2>`},
	} {
		if strings.Count(text, change[0]) != 1 {
			return "", "", fmt.Errorf("the specification no longer holds %s once", change[0])
		}
		text = strings.Replace(text, change[0], change[1], 1)
	}
	return text, version, nil
}

// copyFiles writes the style, the pictures and the fonts over the ones of an earlier build.
func copyFiles(folder string) error {
	if err := os.MkdirAll(filepath.Join(folder, "fonts"), 0o755); err != nil {
		return err
	}
	fonts, err := files.ReadDir("fonts")
	if err != nil {
		return err
	}
	names := []string{"style.css", "og-home.png", "og-dogtag.png"}
	for _, font := range fonts {
		names = append(names, "fonts/"+font.Name())
	}
	for _, name := range names {
		text, err := files.ReadFile(name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(folder, filepath.FromSlash(name)), text, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// write turns Markdown into HTML.
func write(text []byte) (string, error) {
	var out bytes.Buffer
	markdown := goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithParserOptions(parser.WithAutoHeadingID()))
	err := markdown.Convert(text, &out)
	return out.String(), err
}

var (
	table = regexp.MustCompile(`(?s)<table>.*?</table>`)
	head  = regexp.MustCompile(`(?s)<th(?: [^>]*)?>(.*?)</th>`)
	row   = regexp.MustCompile(`(?s)<tr>.*?</tr>`)
)

// label writes the head of its column on each cell, since a phone shows a table's cells one below the other.
func label(page string) string {
	return table.ReplaceAllStringFunc(page, func(text string) string {
		heads := head.FindAllStringSubmatch(text, -1)
		return row.ReplaceAllStringFunc(text, func(cells string) string {
			for _, name := range heads {
				cells = strings.Replace(cells, "<td>", `<td data-label="`+name[1]+`">`, 1)
			}
			return cells
		})
	})
}
