package names

import (
	"slices"
	"strings"
)

// verdict is what the grammar in docs/specification.md says of one path.
type verdict struct {
	checked, right bool
	kinds          []string
}

// plain judges a path by the grammar alone, written before the parser and without its shortcuts, so the two can be held against each other.
// It tries every way to cut the name into a first part and kinds, and asks each condition of the grammar in turn.
func plain(l *List, path string) verdict {
	folders := strings.Split(path, "/")
	name := folders[len(folders)-1]
	folders = folders[:len(folders)-1]

	ending, separator, language := "", "", ""
	for _, one := range l.Languages {
		for _, end := range one.Endings {
			if strings.HasSuffix(name, end) && len(name) > len(end) && len(end) > len(ending) {
				ending, separator, language = end, one.Separator, one.Name
				if own, set := l.separators[end]; set {
					separator = own
				}
			}
		}
	}
	if ending == "" {
		return verdict{}
	}
	stem := strings.TrimSuffix(name, ending)
	start := 0
	for start < len(stem) && stem[start:start+1] == separator {
		start++
	}
	parts := strings.Split(stem[start:], separator)
	parts[0] = stem[:start] + parts[0]

	// counts reports whether the word is a kind when these words follow it.
	counts := func(word string, after []string) bool {
		for _, kind := range l.Kinds {
			if kind.Name != word || len(kind.Languages) > 0 && !slices.Contains(kind.Languages, language) {
				continue
			}
			if len(kind.Before) == 0 {
				return true
			}
			for _, wanted := range kind.Before {
				if slices.Contains(after, wanted) {
					return true
				}
			}
		}
		return false
	}
	cut := len(parts)
	for try := len(parts); try >= 1; try-- {
		all := true
		for i := try; i < len(parts); i++ {
			all = all && counts(parts[i], parts[i+1:])
		}
		if all {
			cut = try
		}
	}
	kinds, before := parts[cut:], parts[:cut]

	right := separator != "." || strings.Trim(parts[0], ".") != ""
	for i := range kinds {
		for j := range i {
			right = right && place(l, kinds[j]) < place(l, kinds[i])
		}
	}
	if separator == "." {
		free := false
		for _, folder := range folders {
			free = free || slices.Contains(l.Free, folder)
		}
		right = right && (len(before) == 1 || len(before) == 2 && free && before[1] != "")
	}
	other := "."
	if separator == "." {
		other = "_"
	}
	last := strings.Join(before, separator)
	if at := strings.LastIndex(last, other); at >= 0 && strings.Trim(last[:at], "._") != "" && counts(last[at+1:], kinds) {
		right = false
	}
	return verdict{true, right, kinds}
}

func place(l *List, name string) int {
	for _, kind := range l.Kinds {
		if kind.Name == name {
			return slices.Index(l.Places, kind.Place)
		}
	}
	return -1
}
