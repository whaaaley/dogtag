// Package settings reads what a project's dogtag.toml adds to the standard.
package settings

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/pelletier/go-toml/v2"
	"github.com/whaaaley/dogtag/names"
)

type Settings struct {
	list *names.List
	keep []*regexp.Regexp
}

type file struct {
	Version    int               `toml:"version"`
	Kinds      []kind            `toml:"kind"`
	Separators map[string]string `toml:"separators"`
	Keep       []keep            `toml:"keep"`
}

type kind struct {
	Name      string   `toml:"name"`
	Promise   string   `toml:"promise"`
	Languages []string `toml:"languages"`
	Place     string   `toml:"place"`
}

type keep struct {
	Path string `toml:"path"`
	Why  string `toml:"why"`
}

// longest is the longest path to keep in characters, as long as any a system can open, so that its pattern always compiles.
const longest = 4096

// Read reads the text of a dogtag.toml, or gives the standard alone when there is no such file and the text is nil.
func Read(text []byte) (*Settings, error) {
	s := &Settings{list: names.Standard()}
	if text == nil {
		return s, nil
	}
	var f file
	// The decoder matches keys in any case, so their names are checked on their own.
	var keys map[string]any
	if err := errors.Join(toml.Unmarshal(text, &keys), toml.Unmarshal(text, &f)); err != nil {
		return nil, err
	}
	if err := unknown(keys, "", "version", "kind", "separators", "keep"); err != nil {
		return nil, err
	}
	if f.Version != 1 {
		return nil, fmt.Errorf("it has version %d, and dogtag reads version 1", f.Version)
	}
	for _, table := range tables(keys["kind"]) {
		if err := unknown(table, "kind.", "name", "promise", "languages", "place"); err != nil {
			return nil, err
		}
	}
	for _, table := range tables(keys["keep"]) {
		if err := unknown(table, "keep.", "path", "why"); err != nil {
			return nil, err
		}
	}
	for _, k := range f.Kinds {
		if err := s.list.Add(names.Kind{Name: k.Name, Promise: k.Promise, Languages: k.Languages, Place: k.Place}); err != nil {
			return nil, err
		}
	}
	for _, ending := range slices.Sorted(maps.Keys(f.Separators)) {
		if err := s.list.Separate(ending, f.Separators[ending]); err != nil {
			return nil, err
		}
	}
	for _, k := range f.Keep {
		switch {
		case k.Path == "":
			return nil, errors.New("a name to keep has no path")
		case strings.TrimSpace(k.Why) == "":
			return nil, fmt.Errorf("the name to keep %q has no why", k.Path)
		case utf8.RuneCountInString(k.Path) > longest:
			return nil, fmt.Errorf("a name to keep has a path of %d characters, and at most %d are read", utf8.RuneCountInString(k.Path), longest)
		}
		s.keep = append(s.keep, pattern(k.Path))
	}
	return s, nil
}

// tables gives the tables of an array such as [[kind]].
func tables(value any) []map[string]any {
	var found []map[string]any
	list, _ := value.([]any)
	for _, one := range list {
		if table, ok := one.(map[string]any); ok {
			found = append(found, table)
		}
	}
	return found
}

func unknown(table map[string]any, under string, known ...string) error {
	for _, key := range slices.Sorted(maps.Keys(table)) {
		if !slices.Contains(known, key) {
			return fmt.Errorf("it has an unknown key: %s%s", under, key)
		}
	}
	return nil
}

// pattern reads a path in which ** stands for any characters and * for any but a slash.
func pattern(path string) *regexp.Regexp {
	text := regexp.QuoteMeta(path)
	text = strings.ReplaceAll(text, `\*\*`, `.*`)
	text = strings.ReplaceAll(text, `\*`, `[^/]*`)
	return regexp.MustCompile(`(?s)\A` + text + `\z`)
}

// Check gives a *names.Failure when the name of the file at path is wrong and not one to keep.
func (s *Settings) Check(path string) error {
	_, err := s.list.Read(path)
	if err != nil && slices.ContainsFunc(s.keep, func(keep *regexp.Regexp) bool { return keep.MatchString(path) }) {
		return nil
	}
	return err
}
