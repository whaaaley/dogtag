// Package settings reads what a project's dogtag.toml adds to the standard.
package settings

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/pelletier/go-toml/v2"
	"github.com/whaaaley/dogtag/names"
)

type Settings struct {
	// Below leads from the root of the project to the folder that the paths start in, and is empty at the root.
	Below string
	// Back leads from the folder of the settings to the one that the paths start in. When they are the same it is empty or ".".
	Back string

	list *names.List
	keep []*regexp.Regexp
}

// file takes its keys from the names of its fields.
type file struct {
	Version    int
	Tag        []names.Tag
	Separators map[string]string
	Keep       []struct{ Path, Why string }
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
	if err := unknown(keys, "", "version", "tag", "separators", "keep"); err != nil {
		return nil, err
	}
	if f.Version != 1 {
		return nil, fmt.Errorf("it has version %d, and dogtag reads version 1", f.Version)
	}
	for _, part := range []struct {
		name string
		keys []string
	}{{"tag", []string{"name", "promise", "languages", "place"}}, {"keep", []string{"path", "why"}}} {
		tables, _ := keys[part.name].([]any)
		for _, table := range tables {
			// The second decoding took each one for a table, so it is one.
			if err := unknown(table.(map[string]any), part.name+".", part.keys...); err != nil {
				return nil, err
			}
		}
	}
	for _, tag := range f.Tag {
		if err := s.list.Add(tag); err != nil {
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

// Lists reports whether a listed language has the file's ending.
func (s *Settings) Lists(file string) bool { return s.list.Lists(file) }

// Judge gives the tags of a file and what is wrong with it, its name before its folders, and whether it is one to keep all the same.
func (s *Settings) Judge(file string) (tags []string, wrong []*names.Failure, kept bool) {
	whole := from(s.Below, file)
	tags, name := s.list.Read(whole)
	for _, err := range []error{name, s.list.Place(whole)} {
		var failure *names.Failure
		if errors.As(err, &failure) {
			wrong = append(wrong, failure)
		}
	}
	kept = len(wrong) > 0 && slices.ContainsFunc(s.keep, func(keep *regexp.Regexp) bool { return keep.MatchString(from(s.Back, file)) })
	return tags, wrong, kept
}

// from leads a path on from another folder. A whole path stays as it is.
func from(folder, file string) string {
	if folder == "" || filepath.IsAbs(file) {
		return file
	}
	return path.Join(folder, file)
}
