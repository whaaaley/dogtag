package main

import (
	"bytes"
	"fmt"
	"html/template"
	"maps"
)

// source is the text the pages are made from.
type source struct {
	layout, specification, dogtag []byte
	logos                         map[string][]byte
}

type page struct {
	Title, Description, Address, Version string
	// The picture a link to the page shows, drawn by scripts/share.sh, and its words.
	Picture, PictureText string
	Home                 bool
	Text                 template.HTML
}

const address = "https://whaaaley.github.io/dogtag/"

// pages gives each page, the site's map and the logos, by the name of its file.
func (s source) pages() (map[string][]byte, error) {
	layout, err := template.New("page.html").Parse(string(s.layout))
	if err != nil {
		return nil, err
	}
	specification, err := write(s.specification)
	if err != nil {
		return nil, err
	}
	specification, version, err := home(specification)
	if err != nil {
		return nil, err
	}
	pages := map[string][]byte{"sitemap.xml": fmt.Appendf(nil, `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>%s</loc></url><url><loc>%sdogtag.html</loc></url></urlset>
`, address, address)}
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
			Text:        template.HTML(s.dogtag),
		},
	} {
		p.Version = version
		var out bytes.Buffer
		if err := layout.Execute(&out, p); err != nil {
			return nil, err
		}
		pages[file] = []byte(label(out.String()))
	}
	maps.Copy(pages, s.logos)
	return pages, nil
}
