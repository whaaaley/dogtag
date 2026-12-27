package main

import (
	"embed"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

//go:embed page.html dogtag.html style.css og-home.png og-dogtag.png fonts
var files embed.FS

// read gives what the pages are made from, and refuses to build into the folder of the sources.
func read(root, folder string) (from source, err error) {
	// The pages have the names of their sources, so building into the sources would overwrite them.
	sources, err := os.Stat(filepath.Join(root, "site"))
	if err != nil {
		return from, err
	}
	if target, err := os.Stat(folder); err == nil && os.SameFile(sources, target) {
		return from, fmt.Errorf("%s holds the website's sources, so name another folder", folder)
	}
	if from.layout, err = files.ReadFile("page.html"); err != nil {
		return from, err
	}
	if from.dogtag, err = files.ReadFile("dogtag.html"); err != nil {
		return from, err
	}
	if from.specification, err = os.ReadFile(filepath.Join(root, "docs", "specification.md")); err != nil {
		return from, err
	}
	from.logos = map[string][]byte{}
	for _, name := range []string{"dogtag-header.svg", "dogtag-header-light.svg"} {
		if from.logos[name], err = os.ReadFile(filepath.Join(root, "assets", name)); err != nil {
			return from, err
		}
	}
	return from, nil
}

// save writes the pages, and the style, pictures and fonts they use, over the ones of an earlier build.
func save(folder string, pages map[string][]byte) error {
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
	// In one order, so that the map, which names the pages, comes after them.
	for _, name := range slices.Sorted(maps.Keys(pages)) {
		if err := os.WriteFile(filepath.Join(folder, name), pages[name], 0o644); err != nil {
			return err
		}
	}
	return nil
}
