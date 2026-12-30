package names

import (
	"slices"
	"strings"
)

// Lists reports whether a listed language has the ending of the file at path.
func (l *List) Lists(path string) bool {
	_, ending := l.ending(path[strings.LastIndex(path, "/")+1:])
	return ending != ""
}

// ending gives the longest ending that leaves something of the name before it, and its language.
func (l *List) ending(base string) (of Language, longest string) {
	for _, language := range l.Languages {
		for _, ending := range language.Endings {
			if len(ending) > len(longest) && len(base) > len(ending) && strings.HasSuffix(base, ending) {
				of, longest = language, ending
			}
		}
	}
	return of, longest
}

func (l *List) cut(path string) name {
	at := strings.LastIndex(path, "/") + 1
	n := name{list: l, folder: path[:at]}
	base := path[at:]
	language, ending := l.ending(base)
	if ending == "" {
		return n
	}
	n.language, n.separator, n.ending = language.Name, language.Separator, ending
	if own, set := l.separators[n.ending]; set {
		n.separator = own
	}
	stem := strings.TrimSuffix(base, n.ending)
	words := n.split(stem)
	tags := len(words)
	for tags > 1 && n.counts(words[tags-1], words[tags:]) {
		tags--
	}
	n.front, n.tags = strings.Join(words[:tags], n.separator), words[tags:]
	n.first, n.loose = n.open(n.front)
	return n
}

// split cuts at the separators, but for those in front, as in .eslintrc.js, which belong to the first word.
func (n name) split(text string) []string {
	leading := len(text) - len(strings.TrimLeft(text, n.separator))
	words := strings.Split(text[leading:], n.separator)
	words[0] = text[:leading] + words[0]
	return words
}

// open gives the first word of a front and the loose ones after it. Where _ joins the parts it joins ordinary words too, so all of it is the first word.
func (n name) open(front string) (string, []string) {
	if n.separator == "_" {
		return front, nil
	}
	words := n.split(front)
	return words[0], words[1:]
}

// known reports whether the word is a tag in this language, wherever it stands.
func (n name) known(word string) bool {
	tag, listed := n.list.tags[word]
	return listed && (len(tag.Languages) == 0 || slices.Contains(tag.Languages, n.language))
}
