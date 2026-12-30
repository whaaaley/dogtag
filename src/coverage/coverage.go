// Package coverage counts how many of a project's names follow the standard.
package coverage

import (
	"cmp"
	"iter"
	"maps"
	"path"
	"slices"

	"github.com/whaaaley/dogtag/src/settings"
)

// Count holds what the names say. Names is Follow, Kept and Wrong together.
type Count struct {
	Names   int      `json:"names"`
	Follow  int      `json:"follow"`
	Tagged  int      `json:"tagged"` // of those that follow
	Kept    int      `json:"kept"`   // despite a fault, by dogtag.toml
	Wrong   int      `json:"wrong"`
	Other   int      `json:"other"` // files whose ending no listed language has
	Folders []Folder `json:"folders"`
}

// Folder counts the names right in it, and holds at least one that is wrong.
type Folder struct {
	Path  string `json:"path"`
	Names int    `json:"names"`
	Wrong int    `json:"wrong"`
}

// Of counts the names of the files at these paths, in the order Git lists them. The folder with the most wrong names comes first.
func Of(paths iter.Seq[string], rules *settings.Settings) Count {
	var count Count
	folders := map[string]Folder{}
	last := ""
	for file := range paths {
		// Git names a file in conflict once for each side, one after another.
		if file == last {
			continue
		}
		last = file
		if !rules.Lists(file) {
			count.Other++
			continue
		}
		tags, wrong, kept := rules.Judge(file)
		in := path.Dir(file)
		folder := folders[in]
		folder.Path = in
		folder.Names++
		count.Names++
		switch {
		case len(wrong) == 0:
			count.Follow++
			if len(tags) > 0 {
				count.Tagged++
			}
		case kept:
			count.Kept++
		default:
			count.Wrong++
			folder.Wrong++
		}
		folders[in] = folder
	}
	count.Folders = slices.SortedFunc(maps.Values(folders), func(a, b Folder) int {
		return cmp.Or(cmp.Compare(b.Wrong, a.Wrong), cmp.Compare(a.Names, b.Names), cmp.Compare(a.Path, b.Path))
	})
	count.Folders = slices.DeleteFunc(count.Folders, func(f Folder) bool { return f.Wrong == 0 })
	return count
}
