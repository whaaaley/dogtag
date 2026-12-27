// Package names checks file names against Conventional Files.
package names

import (
	"cmp"
	_ "embed" // for standard.json
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

//go:embed standard.json
var standard []byte

// List is the standard, with what one project adds to it.
type List struct {
	Places    []string   `json:"places"`
	Free      []string   `json:"free"`
	Languages []Language `json:"languages"`
	Tags      []Tag      `json:"tags"`
	Folders   []Folder   `json:"folders"`
	Samples   []Sample   `json:"samples"`
	Paths     []Path     `json:"paths"`
	// separators holds what a project sets for an ending, places where each tag stands in Places, and folders where each folder stands in Folders.
	separators map[string]string
	places     map[string]int
	folders    map[string]int
}

type Language struct {
	Name      string `json:"name"`
	Separator string `json:"separator"`
	// Fixed says that the language itself reads the separator, so no project sets another.
	Fixed   bool     `json:"fixed"`
	Endings []string `json:"endings"`
}

// Tag is a word that promises something. Without Languages it is for every language, and with Before it counts only when one of those follows it in the name.
type Tag struct {
	Name      string   `json:"name"`
	Place     string   `json:"place"`
	Promise   string   `json:"promise"`
	Languages []string `json:"languages"`
	Before    []string `json:"before"`
	Good      []string `json:"good"`
	Bad       []string `json:"bad"`
	own       bool
}

type Sample struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
	Good bool     `json:"good"`
}

// Path is a sample of what the folders of a file may be.
type Path struct {
	Path string `json:"path"`
	Good bool   `json:"good"`
	Why  string `json:"why"`
}

// Failure is a name that breaks a rule, and what to do about it. Name is the whole path with the file's name put right and its folders as they were, or empty when no name follows from this one.
type Failure struct{ Reason, Next, Name string }

func (f *Failure) Error() string { return f.Reason }

// Standard gives a list of its own to each caller.
func Standard() *List {
	l := &List{separators: map[string]string{}, places: map[string]int{}, folders: map[string]int{}}
	if err := json.Unmarshal(standard, l); err != nil {
		panic(err) // the file is built in, and the tests read it
	}
	for _, tag := range l.Tags {
		l.places[tag.Name] = slices.Index(l.Places, tag.Place)
	}
	for i, folder := range l.Folders {
		l.folders[folder.Name] = i
	}
	return l
}

var word = regexp.MustCompile(`^[a-z][a-z0-9]*$`)

// Add adds a project's own tag.
func (l *List) Add(tag Tag) error {
	tag.Place = cmp.Or(tag.Place, "holds")
	var languages []string
	for _, language := range l.Languages {
		languages = append(languages, language.Name)
	}
	at := slices.IndexFunc(l.Tags, func(k Tag) bool { return k.Name == tag.Name })
	switch {
	case !word.MatchString(tag.Name):
		return fmt.Errorf("the tag %q must be lowercase letters and digits", tag.Name)
	case at >= 0 && l.Tags[at].own:
		return fmt.Errorf("the tag %q is listed twice", tag.Name)
	case at >= 0:
		return fmt.Errorf("the tag %q is already in the standard", tag.Name)
	case strings.TrimSpace(tag.Promise) == "":
		return fmt.Errorf("the tag %q has no promise", tag.Name)
	case !slices.Contains(l.Places, tag.Place):
		return fmt.Errorf("the tag %q names the place %q, which is not one of %s", tag.Name, tag.Place, strings.Join(l.Places, ", "))
	}
	for _, language := range tag.Languages {
		if !slices.Contains(languages, language) {
			return fmt.Errorf("the tag %q names the language %q, which is not one of %s", tag.Name, language, strings.Join(languages, ", "))
		}
	}
	tag.own = true
	l.Tags = append(l.Tags, tag)
	l.places[tag.Name] = slices.Index(l.Places, tag.Place)
	return nil
}

// Separate sets another separator for one ending.
func (l *List) Separate(ending, separator string) error {
	at := slices.IndexFunc(l.Languages, func(language Language) bool { return slices.Contains(language.Endings, ending) })
	if at < 0 {
		return fmt.Errorf("no language in the standard has the ending %q", ending)
	}
	if separator != "." && separator != "_" {
		return fmt.Errorf(`the separator for %s is %q, and only "." and "_" are possible`, ending, separator)
	}
	if language := l.Languages[at]; language.Fixed && separator != language.Separator {
		return fmt.Errorf("%s reads names itself, so %s files keep %q", language.Name, ending, language.Separator)
	}
	l.separators[ending] = separator
	return nil
}

func (l *List) tag(name string) (Tag, bool) {
	at := slices.IndexFunc(l.Tags, func(tag Tag) bool { return tag.Name == name })
	if at < 0 {
		return Tag{}, false
	}
	return l.Tags[at], true
}
