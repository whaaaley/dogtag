package main

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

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
