package settings

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/whaaaley/dogtag/names"
)

// read gives the settings a text holds.
func read(t *testing.T, text string) *Settings {
	t.Helper()
	s, err := Read([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestRead(t *testing.T) {
	s := read(t, `version = 1
[[tag]]
name = "check"
promise = "Looks for one sort of mistake, and changes nothing."
languages = ["typescript"]
[[tag]]
name = "sample"
promise = "Shows what a check finds."
place = "purpose"
[separators]
".rs" = "."
[[keep]]
path = "src/routes/**"
why = "The router reads the address from the file's name."
[[keep]]
path = "gen/*.test.go"
why = "A generator writes them."
`)
	for path, good := range map[string]bool{
		"loops.check.ts": true, "loops.check.rs": false, "loops.check.sample.ts": true, "loops.sample.check.ts": false, "loops.sample.rs": true, "read.test.rs": true, "read_test.rs": false,
		"src/routes/posts.$id.tsx": true, "src/routes/a/b/posts.$id.tsx": true, "src/routes.x.ts": false, "lib/src/routes/posts.$id.tsx": false,
		"gen/api.test.go": true, "gen/deep/api.test.go": false, "gen/api_test_edge.go": false, "api.test.go": false,
	} {
		if wrong := s.Check(path); (len(wrong) == 0) != good {
			t.Errorf("%s: want right %t, got %v", path, good, reasons(wrong))
		}
	}
}

func TestReadNothing(t *testing.T) {
	s, err := Read(nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.Check("read_hot_edge.go") != nil || s.Check("read_edge_hot.go") == nil {
		t.Error("without settings the standard alone must hold")
	}
}

func TestRefusedSettings(t *testing.T) {
	tag := "version = 1\n[[tag]]\n"
	keep := "version = 1\n[[keep]]\n"
	for text, want := range map[string]string{
		"# only a comment\n":                             "it has version 0, and dogtag reads version 1",
		"version = 2\n":                                  "it has version 2, and dogtag reads version 1",
		"version = 1\ntags = []\n":                       "it has an unknown key: tags",
		"Version = 1\n":                                  "it has an unknown key: Version",
		tag + "name = \"a\"\nPromise = \"b\"\n":          "it has an unknown key: tag.Promise",
		keep + "path = \"a\"\nreason = \"b\"\n":          "it has an unknown key: keep.reason",
		tag + "name = \"check\"\n":                       `the tag "check" has no promise`,
		tag + "name = \"hot\"\npromise = \"Runs.\"\n":    `the tag "hot" is already in the standard`,
		keep + "path = \"a.ts\"\n":                       `the name to keep "a.ts" has no why`,
		keep + "path = \"a.ts\"\nwhy = \" \"\n":          `the name to keep "a.ts" has no why`,
		keep + "why = \"Because.\"\n":                    "a name to keep has no path",
		"version = 1\n[separators]\n\".java\" = \"_\"\n": `no language in the standard has the ending ".java"`,
		"version = 1\n[separators]\n\".go\" = \".\"\n":   `go reads names itself, so .go files keep "_"`,
		"version = 1\n[separators]\n\".rs\" = \"-\"\n":   `the separator for .rs is "-", and only "." and "_" are possible`,
		"version = \n":                                   "toml: ",
		"version = \"1\"\n":                              "toml: ",
	} {
		if _, err := Read([]byte(text)); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%q: got %v, want %s", text, err, want)
		}
	}
}

func TestLongestPathCountsCharacters(t *testing.T) {
	for path, want := range map[string]string{
		strings.Repeat("é", 4096):  "",
		strings.Repeat("é*", 2048): "",
		strings.Repeat("é", 4097):  "a name to keep has a path of 4097 characters, and at most 4096 are read",
	} {
		_, err := Read([]byte("version = 1\n[[keep]]\npath = \"" + path + "\"\nwhy = \"Because.\"\n"))
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != want {
			t.Errorf("a path of %d bytes: want %q, got %q", len(path), want, got)
		}
	}
}

func reasons(wrong []*names.Failure) string {
	var said []string
	for _, failure := range wrong {
		said = append(said, failure.Reason)
	}
	return strings.Join(said, "; ")
}

func TestFolders(t *testing.T) {
	s := read(t, "version = 1\n[[keep]]\npath = \"tools/*\"\nwhy = \"One package.\"\n")
	for path, want := range map[string]string{
		"docs/read_edge_hot.go":  `"hot" comes before "edge"; "docs" holds no code`,
		"docs/read.go":           `"docs" holds no code`,
		"tools/read_edge_hot.go": "",
		"cmd/read.go":            `the file lies loose in "cmd", which has a folder for each thing`,
		"core/read.go":           `the folder "core" stands outside src and lib`,
		"src/core/read.go":       "",
	} {
		if got := reasons(s.Check(path)); got != want {
			t.Errorf("%s: got %s, want %s", path, got, want)
		}
	}
	if s.Judge("docs/read.go") != (Verdict{Wrong: true}) || s.Judge("tools/read_hot.go") != (Verdict{Kept: true}) || s.Judge("src/core/read_hot.go") != (Verdict{Follows: true, Tagged: true}) {
		t.Error("the verdict leaves the folders out")
	}
	// Paths start below the root, and the ones to keep are read from there on.
	s.Below = "src/edges"
	whole, err := filepath.Abs("docs/a.go")
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"notes.db.ts":           "",
		"core/read.go":          "",
		"tools/read.go":         "",
		"../scripts/read.go":    `the folder "scripts" stands inside src`,
		"../../docs/read.go":    `"docs" holds no code`,
		"../../../docs/a.go":    "",
		filepath.ToSlash(whole): "",
	} {
		if got := reasons(s.Check(path)); got != want {
			t.Errorf("%s below src/edges: got %s, want %s", path, got, want)
		}
	}
}
