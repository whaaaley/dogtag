// Command tree makes what scripts/bench times dogtag and ls-lint on: a small and a large tree of TypeScript files, one with wrong names, and an .ls-lint.yml that says what dogtag's list says of them.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/whaaaley/dogtag/names"
)

func main() {
	if len(os.Args) != 2 {
		fail("usage: tree <folder>")
	}
	list := names.Standard()
	var words []string
	for _, tag := range list.Tags {
		if len(tag.Languages) == 0 || slices.Contains(tag.Languages, "typescript") {
			words = append(words, tag.Name)
		}
	}
	// Every way to put up to three tags between a name and .ts, sorted by what dogtag says of it.
	good, bad := []string{""}, []string{".utils", ".cache.test"}
	var add func(tags string, left int)
	add = func(tags string, left int) {
		if left == 0 {
			return
		}
		for _, word := range words {
			next := tags + "." + word
			if _, err := list.Read("a" + next + ".ts"); err == nil {
				good = append(good, next)
			} else {
				bad = append(bad, next)
			}
			add(next, left-1)
		}
	}
	add("", 3)

	// ls-lint takes the most exact ending that has a rule, so each right one passes, as every name here is lowercase, and every other one meets a rule that no name fits.
	var config strings.Builder
	config.WriteString("ls:\n")
	for _, tags := range good {
		fmt.Fprintf(&config, "  %s.ts: lowercase\n", tags)
	}
	for stars := 1; stars <= 3; stars++ {
		fmt.Fprintf(&config, "  %s.ts: 'regex:[^\\s\\S]'\n", strings.Repeat(".*", stars))
	}
	config.WriteString("ignore:\n  - .git\n")

	for name, files := range map[string]int{"small": 1_000, "large": 100_000} {
		plant(name, config.String(), files, good)
	}
	paths := plant("wrong", config.String(), len(good)+len(bad), append(slices.Clone(good), bad...))
	refused := paths[len(good):]
	slices.Sort(refused)
	check(os.WriteFile(filepath.Join(os.Args[1], "expected.txt"), []byte(strings.Join(refused, "\n")+"\n"), 0o644))
}

// plant writes a tree of empty files, 50 to a folder, whose names take these tags in turn, and gives their paths.
func plant(name, config string, files int, tags []string) []string {
	var paths []string
	root := filepath.Join(os.Args[1], name)
	for i := range files {
		folder := filepath.Join("src", fmt.Sprintf("part%d", i/2500), fmt.Sprintf("piece%d", i/50))
		if i%50 == 0 {
			check(os.MkdirAll(filepath.Join(root, folder), 0o755))
		}
		path := filepath.Join(folder, fmt.Sprintf("file%d%s.ts", i, tags[i%len(tags)]))
		check(os.WriteFile(filepath.Join(root, path), nil, 0o644))
		paths = append(paths, path)
	}
	check(os.WriteFile(filepath.Join(root, ".ls-lint.yml"), []byte(config), 0o644))
	return paths
}

func check(err error) {
	if err != nil {
		fail(err.Error())
	}
}

func fail(reason string) {
	fmt.Fprintln(os.Stderr, "tree:", reason)
	os.Exit(2)
}
