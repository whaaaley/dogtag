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
	work := os.Args[1]
	good, bad := tags(names.Standard())
	config := lintConfig(good)
	for name, files := range map[string]int{"small": 1_000, "large": 100_000} {
		check(plant(filepath.Join(work, name), config, paths(files, good)))
	}
	all := paths(len(good)+len(bad), append(slices.Clone(good), bad...))
	check(plant(filepath.Join(work, "wrong"), config, all))
	refused := all[len(good):]
	slices.Sort(refused)
	check(os.WriteFile(filepath.Join(work, "expected.txt"), []byte(strings.Join(refused, "\n")+"\n"), 0o644))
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
