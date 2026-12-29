package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/whaaaley/dogtag/src/coverage"
	"github.com/whaaaley/dogtag/src/settings"
)

const page = `NAME
    dogtag - check that file names keep to Conventional Files

SYNOPSIS
    dogtag
    dogtag --staged
    dogtag <path>...
    dogtag cov [--json]
    dogtag --version
    dogtag help

DESCRIPTION
    Dogtag reads file names, never what is in the files, and checks
    that the tags in each one are known and stand in their order, and
    that folders the standard names stand where it says.
    Without arguments it checks every file Git tracks in the current
    folder and below. A file whose ending no listed language has, such
    as a .md file, passes unchecked.

OPTIONS
    --staged
        Check only the files staged as new, copied or renamed, as a
        pre-commit hook does.

    <path>...
        Check these names, whether or not such files exist. A file
        called cov or help is checked as ./cov or ./help.

    cov, coverage
        Print how many of the names follow the standard, and the
        folders with the most names to change. Run it at the project's
        root to count every file.

    cov --json
        Print the same counts as one line of JSON.

    --version, -v
        Print the version dogtag was built at, such as v0.1.4, or
        (devel) for a build outside a release.

    help, --help
        Print this page.

EXIT STATUS
    0    every name passes and nothing is printed, or the page,
         version or coverage asked for was printed
    1    a file's name or folder breaks a rule, each one named on
         stderr
    2    dogtag could not check, for the reason on stderr

FILES
    ./dogtag.toml
        Optional: version = 1, tags, separators and names to keep.
        The nearest one counts, from the current folder up to the
        repository's root.
`

const settingsFile = "dogtag.toml"

func Run(args []string, stdout, stderr io.Writer) int {
	say := func(reason, next string) { fmt.Fprintf(stderr, "dogtag: %s\nnext: %s\n", plain(reason), plain(next)) }
	stop := func(reason, next string) int {
		say(reason, next)
		return 2
	}
	var paths []string
	var err error
	covering, given := false, false
	switch {
	case len(args) == 1 && (args[0] == "help" || args[0] == "--help"):
		fmt.Fprint(stdout, page)
		return 0
	case len(args) == 1 && (args[0] == "--version" || args[0] == "-v"):
		fmt.Fprintln(stdout, "dogtag", version())
		return 0
	case len(args) == 0:
		paths, err = tracked()
	case len(args) == 1 && args[0] == "--staged":
		paths, err = staged()
	case covers(args[0]) && (len(args) == 1 || len(args) == 2 && args[1] == "--json"):
		covering = true
		paths, err = tracked()
	case covers(args[0]) || slices.ContainsFunc(args, func(arg string) bool { return arg == "" || arg[0] == '-' }):
		return stop("usage: dogtag | dogtag --staged | dogtag <path>... | dogtag cov [--json] | dogtag --version | dogtag help", "run dogtag help for the full usage")
	default:
		for _, arg := range args {
			if isFolder(arg) {
				return stop(arg+" is a folder", "run dogtag inside it to check all its files, or name the files")
			}
		}
		paths, given = slices.Clone(args), true
	}
	if errors.Is(err, errNoGit) {
		return stop(err.Error(), "install Git, or name the files to check")
	}
	if err != nil {
		return stop(err.Error(), "run dogtag in a Git repository, or name the files to check")
	}
	at, err := whereabouts()
	if err != nil {
		return stop(err.Error(), "make the current folder and those above it readable, then run dogtag again")
	}
	if given {
		for i, name := range paths {
			short, err := at.fromHere(name)
			if err != nil {
				return stop(err.Error(), "name files in folders that can be read")
			}
			paths[i] = filepath.ToSlash(filepath.Clean(short))
		}
	}
	text, file, back, err := at.readSettings()
	if err != nil {
		return stop(err.Error(), "make "+file+" a file that can be read, then run dogtag again")
	}
	rules, err := settings.Read(text)
	if err != nil {
		return stop(file+": "+err.Error(), "fix "+file+", then run dogtag again")
	}
	rules.Below, rules.Back = at.below, back
	if covering {
		if err := printCoverage(stdout, coverage.Of(paths, rules), len(args) == 2); err != nil {
			return stop("coverage: "+err.Error(), "mend what the line above names, then run dogtag cov again")
		}
		return 0
	}
	code := 0
	for _, path := range paths {
		for _, failure := range rules.Check(path) {
			say(path+": "+failure.Reason, failure.Next)
			code = 1
		}
	}
	return code
}

// covers reports whether an argument asks for the counts, by the short name or the whole word.
func covers(arg string) bool { return arg == "cov" || arg == "coverage" }

// plain takes out what a name could use to write over the terminal, and any line break.
func plain(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return unicode.ReplacementChar
	}, text)
}
