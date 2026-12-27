package names

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

// Folder is a folder's name that promises something, and stands where the list says.
type Folder struct {
	Name string `json:"name"`
	// Where is outside every src folder, inside a src or lib folder, or any.
	Where   string `json:"where"`
	Promise string `json:"promise"`
	// Apart says that it has one folder for each thing, so that no file lies right in it.
	Apart bool `json:"apart"`
	// NoCode says that no file of a listed language lies in it or below, but for those of a tool, below a folder that begins with a dot.
	NoCode bool `json:"nocode"`
	// Rules are what only a look into the files can tell.
	Rules []string `json:"rules"`
}

// Place gives a *Failure without a Name when a folder of the file is wrong, the first one from the root on.
// The file's path leads from the project's root. One that leads anywhere else has no folders to judge.
func (l *List) Place(file string) error {
	way := path.Clean(file)
	if filepath.IsAbs(file) || strings.HasPrefix(way, "/") || strings.HasPrefix(way, "../") {
		return nil
	}
	folders := way[:strings.LastIndex(way, "/")+1]
	tool := strings.HasPrefix(folders, ".") || strings.Contains(folders, "/.")
	var wrong *Failure
	src, inside, last := false, false, ""
	loose := l.listed(way, func(folder *Folder) {
		if wrong == nil {
			wrong = folder.wrong(src, inside, tool)
		}
		src = src || folder.Name == "src"
		inside = inside || src || folder.Name == "lib"
		last = folder.Name
	})
	if wrong == nil && loose {
		wrong = &Failure{Reason: fmt.Sprintf("the file lies loose in %q, which has a folder for each thing", last), Next: "move it into a folder of its own there"}
	}
	// Few files have a fault, so only then is it worth asking whether this one counts.
	if wrong == nil || !l.Lists(file) {
		return nil
	}
	return wrong
}

// wrong gives the rule a folder breaks by standing inside a src folder or not, or inside a src or lib folder or not, and nil when it breaks none. The code of a tool, in a folder that begins with a dot, may lie below any.
func (f *Folder) wrong(src, inside, tool bool) *Failure {
	switch {
	case f.Where == "outside" && src:
		return &Failure{Reason: fmt.Sprintf("the folder %q stands inside src", f.Name), Next: "move it out of src, or give it another name"}
	case f.Where == "inside" && !inside:
		return &Failure{Reason: fmt.Sprintf("the folder %q stands outside src and lib", f.Name), Next: "move it into one of them, or give the folder another name"}
	case f.NoCode && !tool:
		return &Failure{Reason: fmt.Sprintf("%q holds no code", f.Name), Next: "move the file out of it, or list it under [[keep]] in dogtag.toml"}
	}
	return nil
}

// listed hands over the folders of a clean path whose names are read as ones from the list, from the root on. It reports whether the file lies right in one that has a folder for each thing.
func (l *List) listed(path string, give func(*Folder)) (loose bool) {
	for {
		name, rest, more := strings.Cut(path, "/")
		if !more {
			return loose
		}
		// What lies below a folder that begins with a dot belongs to a tool.
		if name != ".." && strings.HasPrefix(name, ".") {
			return false
		}
		path = rest
		at, known := l.folders[name]
		if loose || !known {
			loose = false // a folder right in an apart one has a name of its own
			continue
		}
		give(&l.Folders[at])
		loose = l.Folders[at].Apart
	}
}
