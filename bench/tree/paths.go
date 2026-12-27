package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/whaaaley/dogtag/names"
)

// tags gives every way to put up to three tags between a name and .ts, sorted by what dogtag says of it.
func tags(list *names.List) (good, bad []string) {
	var words []string
	for _, tag := range list.Tags {
		if len(tag.Languages) == 0 || slices.Contains(tag.Languages, "typescript") {
			words = append(words, tag.Name)
		}
	}
	good, bad = []string{""}, []string{".utils", ".cache.test"}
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
	return good, bad
}

// lintConfig writes the .ls-lint.yml that lets these tags pass and no others.
// ls-lint takes the most exact ending that has a rule, so each right one passes, as every name here is lowercase, and every other one meets a rule that no name fits.
func lintConfig(good []string) string {
	var config strings.Builder
	config.WriteString("ls:\n")
	for _, tags := range good {
		fmt.Fprintf(&config, "  %s.ts: lowercase\n", tags)
	}
	for stars := 1; stars <= 3; stars++ {
		fmt.Fprintf(&config, "  %s.ts: 'regex:[^\\s\\S]'\n", strings.Repeat(".*", stars))
	}
	config.WriteString("ignore:\n  - .git\n")
	return config.String()
}

// paths names that many files, 50 to a folder, which take these tags in turn.
func paths(files int, tags []string) []string {
	var paths []string
	for i := range files {
		folder := filepath.Join("src", fmt.Sprintf("part%d", i/2500), fmt.Sprintf("piece%d", i/50))
		paths = append(paths, filepath.Join(folder, fmt.Sprintf("file%d%s.ts", i, tags[i%len(tags)])))
	}
	return paths
}
