package names

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// above gives the folders of a path, without the parts that lead nowhere, such as . and what .. takes back.
func above(file string) []string {
	folders := strings.Split(path.Clean(file), "/")
	return folders[:len(folders)-1]
}

// counted reports whether a folder below these is read as a name from the list, by rules 13 and 15 of docs/specification.md alone.
func counted(l *List, above []string, name string) bool {
	if !slices.ContainsFunc(l.Folders, func(folder Folder) bool { return folder.Name == name }) {
		return false
	}
	if slices.ContainsFunc(above, func(folder string) bool { return folder != ".." && strings.HasPrefix(folder, ".") }) {
		return false
	}
	if len(above) == 0 {
		return true
	}
	last := len(above) - 1
	return !(apart(l, above[last]) && counted(l, above[:last], above[last]))
}

func apart(l *List, name string) bool {
	return slices.ContainsFunc(l.Folders, func(folder Folder) bool { return folder.Name == name && folder.Apart })
}

// placed judges the folders of a path by rules 12 to 15 alone, asking of each folder what stands above it.
func placed(l *List, path string) bool {
	folders := above(path)
	if !plain(l, path).checked || filepath.IsAbs(path) || len(folders) > 0 && (folders[0] == "" || folders[0] == "..") {
		return true
	}
	for i, name := range folders {
		if !counted(l, folders[:i], name) {
			continue
		}
		stands := func(wanted string) bool {
			for j := range i {
				if folders[j] == wanted && counted(l, folders[:j], wanted) {
					return true
				}
			}
			return false
		}
		for _, folder := range l.Folders {
			if folder.Name != name {
				continue
			}
			// Rule 14 lets a tool's folder hold code.
			tool := slices.ContainsFunc(folders[i:], func(below string) bool { return strings.HasPrefix(below, ".") })
			if folder.NoCode && !tool || folder.Where == "outside" && stands("src") || folder.Where == "inside" && !stands("src") && !stands("lib") || folder.Apart && i == len(folders)-1 {
				return false
			}
		}
	}
	return true
}

// holdPlace checks the folders of one path against the plain check.
func holdPlace(t *testing.T, l *List, path string) {
	t.Helper()
	err := l.Place(path)
	if want := placed(l, path); (err == nil) != want {
		t.Fatalf("%s: the rules say right is %t, and Place says %v", path, want, err)
	}
	var failure *Failure
	if err != nil && (!errors.As(err, &failure) || failure.Reason == "" || failure.Next == "" || failure.Name != "") {
		t.Fatalf("%s: %#v is no failure with a reason and a next step alone", path, err)
	}
}

func TestPaths(t *testing.T) {
	l := Standard()
	if len(l.Paths) == 0 {
		t.Fatal("the list has no samples of folders")
	}
	for _, sample := range l.Paths {
		if err := l.Place(sample.Path); (err == nil) != sample.Good {
			t.Errorf("%s: want right %t, since %s, got %v", sample.Path, sample.Good, sample.Why, err)
		}
		holdPlace(t, l, sample.Path)
	}
}

func TestFolderFailures(t *testing.T) {
	l := Standard()
	for path, want := range map[string]Failure{
		"services/worker.ts":       {Reason: `the file lies loose in "services", which has a folder for each thing`, Next: "move it into a folder of its own there"},
		"core/runtime.ts":          {Reason: `the folder "core" stands outside src and lib`, Next: "move it into one of them, or give the folder another name"},
		"src/scripts/release.ts":   {Reason: `the folder "scripts" stands inside src`, Next: "move it out of src, or give it another name"},
		"docs/build.ts":            {Reason: `"docs" holds no code`, Next: "move the file out of it, or list it under [[keep]] in dogtag.toml"},
		"edges/docs/build.ts":      {Reason: `the folder "edges" stands outside src and lib`, Next: "move it into one of them, or give the folder another name"},
		"src/domains/a/tools/b.ts": {Reason: `the folder "tools" stands inside src`, Next: "move it out of src, or give it another name"},
	} {
		var got *Failure
		if err := l.Place(path); !errors.As(err, &got) || *got != want {
			t.Errorf("%s: got %+v, want %+v", path, err, want)
		}
	}
}

// Whether a folder is one from the list decides about the free word too.
func TestFreeWordBelowListedFolders(t *testing.T) {
	l := Standard()
	for path, good := range map[string]bool{
		"src/edges/notes.db.ts": true, "edges/notes.db.ts": true, "../edges/notes.db.ts": true, "/a/edges/notes.db.ts": true,
		"services/edges/notes.db.ts": false, "services/api/src/edges/notes.db.ts": true, "services/edges/src/edges/notes.db.ts": true,
		".github/edges/notes.db.ts": false, ".github/workflows/notes.db.ts": false,
	} {
		if _, err := l.Read(path); (err == nil) != good {
			t.Errorf("%s: want right %t, got %v", path, good, err)
		}
		hold(t, l, path)
	}
}

func TestPathsFromElsewhere(t *testing.T) {
	l := Standard()
	for _, path := range []string{"../docs/build.ts", "../../core/runtime.ts", "/home/docs/build.ts", ".docs/docs/build.ts", "docs/README", "docs/.ts"} {
		if err := l.Place(path); err != nil {
			t.Errorf("%s: %v", path, err)
		}
		holdPlace(t, l, path)
	}
}

// A path that isn't written the shortest way means the same.
func TestPathsWithDots(t *testing.T) {
	l := Standard()
	for path, good := range map[string]bool{
		"./docs/build.ts": false, "docs/./build.ts": false, "src/../docs/build.ts": false, "docs/../src/build.ts": true, "services/./worker.ts": false,
		"./src/core/read.ts": true, "src//core/read.ts": true, "a/../../docs/build.ts": true, "docs/build.ts/": true, "docs/build.ts/.": true,
	} {
		if err := l.Place(path); (err == nil) != good {
			t.Errorf("%s: want right %t, got %v", path, good, err)
		}
		holdPlace(t, l, path)
	}
	for path, good := range map[string]bool{"./src/edges/notes.db.ts": true, "services/./edges/notes.db.ts": false, "edges/../notes.db.ts": false} {
		if _, err := l.Read(path); (err == nil) != good {
			t.Errorf("%s: want right %t, got %v", path, good, err)
		}
		hold(t, l, path)
	}
}

// Every way to put up to three folders above a file, each one from the list, an ordinary one or one of a tool, and up to five of those that differ most.
func TestEveryFolder(t *testing.T) {
	all := []string{"notes", ".github"}
	for _, folder := range Standard().Folders {
		all = append(all, folder.Name)
	}
	try := func(words []string, most int) {
		t.Run(fmt.Sprintf("%d of %d", most, len(words)), func(t *testing.T) {
			t.Parallel()
			l := Standard()
			var add func(folders string, left int)
			add = func(folders string, left int) {
				holdPlace(t, l, folders+"read.go")
				hold(t, l, folders+"read.db.ts")
				if left == 0 {
					return
				}
				for _, word := range words {
					add(folders+word+"/", left-1)
				}
			}
			add("", most)
		})
	}
	try(all, 3)
	try([]string{"notes", ".github", "src", "lib", "services", "tests", "docs", "edges"}, 5)
}
