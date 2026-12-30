package main

import (
	"embed"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

var (
	//go:embed page.html
	layout []byte
	//go:embed dogtag.html
	dogtag []byte
	//go:embed style.css og-home.png og-dogtag.png fonts
	files embed.FS
)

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
	from.layout, from.dogtag = layout, dogtag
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
	for _, among := range []string{"*.*", "fonts/*"} {
		names, err := fs.Glob(files, among)
		if err != nil {
			return err
		}
		for _, name := range names {
			if pages[name], err = files.ReadFile(name); err != nil {
				return err
			}
		}
	}
	// In one order, so that the map, which names the pages, comes after them.
	for _, name := range slices.Sorted(maps.Keys(pages)) {
		if err := os.WriteFile(filepath.Join(folder, filepath.FromSlash(name)), pages[name], 0o644); err != nil {
			return err
		}
	}
	return nil
}
