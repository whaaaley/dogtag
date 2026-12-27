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
	Kinds     []Kind     `json:"kinds"`
	Samples   []Sample   `json:"samples"`
	// separators holds what a project sets for an ending, and places where each kind stands in Places.
	separators map[string]string
	places     map[string]int
}

type Language struct {
	Name      string `json:"name"`
	Separator string `json:"separator"`
	// Fixed says that the language itself reads the separator, so no project sets another.
	Fixed   bool     `json:"fixed"`
	Endings []string `json:"endings"`
}

// Kind is a word that promises something. Without Languages it is for every language, and with Before it counts only when one of those follows it in the name.
type Kind struct {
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
	Name  string   `json:"name"`
	Kinds []string `json:"kinds"`
	Good  bool     `json:"good"`
}

// Failure is a name that breaks a rule, and what to do about it. Name is the whole path with the right name, or empty when no name follows from this one.
type Failure struct{ Reason, Next, Name string }

func (f *Failure) Error() string { return f.Reason }

// Standard gives a list of its own to each caller.
func Standard() *List {
	l := &List{separators: map[string]string{}, places: map[string]int{}}
	if err := json.Unmarshal(standard, l); err != nil {
		panic(err) // the file is built in, and the tests read it
	}
	for _, kind := range l.Kinds {
		l.places[kind.Name] = slices.Index(l.Places, kind.Place)
	}
	return l
}

var word = regexp.MustCompile(`^[a-z][a-z0-9]*$`)

// Add adds a project's own kind.
func (l *List) Add(kind Kind) error {
	kind.Place = cmp.Or(kind.Place, "holds")
	var languages []string
	for _, language := range l.Languages {
		languages = append(languages, language.Name)
	}
	at := slices.IndexFunc(l.Kinds, func(k Kind) bool { return k.Name == kind.Name })
	switch {
	case !word.MatchString(kind.Name):
		return fmt.Errorf("the kind %q must be lowercase letters and digits", kind.Name)
	case at >= 0 && l.Kinds[at].own:
		return fmt.Errorf("the kind %q is listed twice", kind.Name)
	case at >= 0:
		return fmt.Errorf("the kind %q is already in the standard", kind.Name)
	case strings.TrimSpace(kind.Promise) == "":
		return fmt.Errorf("the kind %q has no promise", kind.Name)
	case !slices.Contains(l.Places, kind.Place):
		return fmt.Errorf("the kind %q names the place %q, which is not one of %s", kind.Name, kind.Place, strings.Join(l.Places, ", "))
	}
	for _, language := range kind.Languages {
		if !slices.Contains(languages, language) {
			return fmt.Errorf("the kind %q names the language %q, which is not one of %s", kind.Name, language, strings.Join(languages, ", "))
		}
	}
	kind.own = true
	l.Kinds = append(l.Kinds, kind)
	l.places[kind.Name] = slices.Index(l.Places, kind.Place)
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

func (l *List) kind(name string) (Kind, bool) {
	at := slices.IndexFunc(l.Kinds, func(kind Kind) bool { return kind.Name == name })
	if at < 0 {
		return Kind{}, false
	}
	return l.Kinds[at], true
}
