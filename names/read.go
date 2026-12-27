package names

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// name is a path cut into the parts of the grammar in docs/specification.md.
type name struct {
	list                                *List
	folder, language, separator, ending string
	front                               string   // all that stands before the kinds
	first                               string   // the word of its own, which opens the front
	loose                               []string // the rest of the front, where a dot joins the parts
	kinds                               []string
}

// Read gives the kinds in the name of the file at path, or a *Failure when the name is wrong.
// A file whose ending no language has holds no kinds and is never wrong.
func (l *List) Read(path string) ([]string, error) {
	n := l.cut(path)
	p := n.wrong()
	if p == nil {
		return n.kinds, nil
	}
	if better, ok := n.better(); ok {
		return nil, &Failure{p.reason, "name it " + better[len(n.folder):] + p.after, better}
	}
	return nil, &Failure{Reason: p.reason, Next: cmp.Or(p.instead, "keep one kind of each place, in their order")}
}

func (l *List) cut(path string) name {
	at := strings.LastIndex(path, "/") + 1
	n := name{list: l, folder: path[:at]}
	base := path[at:]
	for _, language := range l.Languages {
		for _, ending := range language.Endings {
			if len(ending) > len(n.ending) && len(base) > len(ending) && strings.HasSuffix(base, ending) {
				n.language, n.separator, n.ending = language.Name, language.Separator, ending
			}
		}
	}
	if n.ending == "" {
		return n
	}
	if own, set := l.separators[n.ending]; set {
		n.separator = own
	}
	stem := strings.TrimSuffix(base, n.ending)
	words := n.split(stem)
	kinds := len(words)
	for kinds > 1 && n.counts(words[kinds-1], words[kinds:]) {
		kinds--
	}
	n.front, n.kinds = strings.Join(words[:kinds], n.separator), words[kinds:]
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

// known reports whether the word is a kind in this language, wherever it stands.
func (n name) known(word string) bool {
	at, listed := n.list.kind(word)
	return listed && (len(at.Languages) == 0 || slices.Contains(at.Languages, n.language))
}

// counts reports whether the word is a kind when these kinds follow it.
func (n name) counts(word string, after []string) bool {
	if !n.known(word) {
		return false
	}
	kind, _ := n.list.kind(word)
	return len(kind.Before) == 0 || slices.ContainsFunc(kind.Before, func(wanted string) bool { return slices.Contains(after, wanted) })
}

// free reports whether a folder of the path names what is outside, so that one word of the name may.
func (n name) free() bool {
	return n.separator == "." && slices.ContainsFunc(strings.Split(n.folder, "/"), func(folder string) bool { return slices.Contains(n.list.Free, folder) })
}

// problem is a rule the name breaks, with what to add after a better name, and what to say where there is none.
type problem struct{ reason, after, instead string }

// wrong gives the first rule the name breaks, or nil.
func (n name) wrong() *problem {
	if n.ending == "" {
		return nil
	}
	if n.separator == "." && strings.Trim(n.first, ".") == "" {
		return &problem{reason: "the name has no word of its own", instead: "put one before " + n.ending}
	}
	if _, word := n.behindOther(n.front, n.kinds); word != "" {
		return &problem{reason: fmt.Sprintf("%q stands behind %q, and %s files use %q", word, other(n.separator), n.ending, n.separator)}
	}
	if len(n.loose) > 1 || len(n.loose) == 1 && (!n.free() || n.loose[0] == "") {
		return n.wrongWord()
	}
	for i := range n.kinds[min(1, len(n.kinds)):] {
		before, kind := n.kinds[i], n.kinds[i+1]
		was, is := n.list.places[before], n.list.places[kind]
		switch {
		case before == kind:
			return &problem{reason: fmt.Sprintf("%q stands there twice", kind)}
		case was == is:
			return &problem{reason: fmt.Sprintf("%q and %q take the same place, and a name has one of them", before, kind), instead: "keep the one that fits, or split the file"}
		case was > is:
			return &problem{reason: fmt.Sprintf("%q comes before %q", kind, before)}
		}
	}
	return nil
}

// wrongWord says which of the loose words has no business there.
func (n name) wrongWord() *problem {
	if slices.Contains(n.loose, "") {
		return &problem{reason: "two dots stand with nothing between them", instead: "take one of them out"}
	}
	unknown := slices.IndexFunc(n.loose, func(word string) bool { return !n.known(word) })
	if unknown < 0 {
		word := n.loose[len(n.loose)-1]
		kind, _ := n.list.kind(word)
		after := ""
		if !slices.ContainsFunc(append(n.loose, n.kinds...), func(word string) bool { return slices.Contains(kind.Before, word) }) {
			after = sayBetter
		}
		return &problem{reason: fmt.Sprintf("%q is a kind only in the name of a %s, and comes before it", word, strings.Join(kind.Before, " or ")), after: after}
	}
	word := n.loose[unknown]
	switch {
	case n.known(strings.ToLower(word)):
		return &problem{reason: fmt.Sprintf("%q is not a kind", word), after: ", since kinds are lowercase"}
	case n.free() && unknown == len(n.loose)-1:
		return &problem{reason: fmt.Sprintf("%q says what is outside, so it comes right after the name", word)}
	}
	return &problem{reason: fmt.Sprintf("%q is not a kind", word), after: sayBetter, instead: "take it out of the name, or list the name under [[keep]] in dogtag.toml"}
}

const sayBetter = ", or say better what it does"

// better gives the path with the nearest name that is right, and false when none follows from this one.
func (n name) better() (string, bool) {
	// Kinds behind the other separator come out one by one, from the end.
	front, kinds := n.front, slices.Clone(n.kinds)
	for {
		rest, word := n.behindOther(front, kinds)
		if word == "" {
			break
		}
		front, kinds = rest, slices.Insert(kinds, 0, word)
	}
	first, words := n.open(front)
	var loose []string
	for _, word := range words {
		switch lower := strings.ToLower(word); {
		case n.known(lower):
			kinds = append(kinds, lower)
		case word != "":
			loose = append(loose, word)
		}
	}
	slices.SortStableFunc(kinds, func(a, b string) int { return n.list.places[a] - n.list.places[b] })
	kinds = slices.Compact(kinds)
	outside := ""
	if n.free() && len(loose) > 0 {
		outside, loose = n.separator+loose[len(loose)-1], loose[:len(loose)-1]
	}
	// A kind that counts only before a test is an ordinary word where there is none.
	kinds = slices.DeleteFunc(kinds, func(kind string) bool {
		alone := !n.counts(kind, kinds)
		if alone {
			loose = append(loose, kind)
		}
		return alone
	})
	for _, word := range loose {
		if strings.ContainsFunc(word, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
			return "", false
		}
		first = join(first, word)
	}
	path := n.folder + strings.Join(append([]string{first + outside}, kinds...), n.separator) + n.ending
	return path, n.list.cut(path).wrong() == nil
}

// behindOther cuts a front at the other separator when a kind stands behind it, as in records.test of records.test.go.
func (n name) behindOther(front string, after []string) (rest, kind string) {
	separator := other(n.separator)
	at := strings.LastIndex(front, separator)
	if at < 1 || strings.Trim(front[:at], "._") == "" || !n.counts(front[at+1:], after) {
		return front, ""
	}
	return front[:at], front[at+1:]
}

// join makes one word of two, the way the first one is written.
func join(first, word string) string {
	for _, separator := range []string{"-", "_"} {
		if strings.Contains(first, separator) {
			return first + separator + word
		}
	}
	letter, size := utf8.DecodeRuneInString(word)
	return first + string(unicode.ToUpper(letter)) + word[size:]
}

func other(separator string) string {
	if separator == "." {
		return "_"
	}
	return "."
}
