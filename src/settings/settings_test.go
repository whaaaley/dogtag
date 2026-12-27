package settings

import (
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	s, err := Read([]byte(`version = 1
[[kind]]
name = "check"
promise = "Looks for one kind of mistake, and changes nothing."
languages = ["typescript"]
[[kind]]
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
`))
	if err != nil {
		t.Fatal(err)
	}
	for path, good := range map[string]bool{
		"loops.check.ts": true, "loops.check.rs": false, "loops.check.sample.ts": true, "loops.sample.check.ts": false, "loops.sample.rs": true, "read.test.rs": true, "read_test.rs": false,
		"src/routes/posts.$id.tsx": true, "src/routes/a/b/posts.$id.tsx": true, "src/routes.x.ts": false, "lib/src/routes/posts.$id.tsx": false,
		"gen/api.test.go": true, "gen/deep/api.test.go": false, "gen/api_test_edge.go": false, "api.test.go": false,
	} {
		if err := s.Check(path); (err == nil) != good {
			t.Errorf("%s: want right %t, got %v", path, good, err)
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
	kind := "version = 1\n[[kind]]\n"
	keep := "version = 1\n[[keep]]\n"
	for text, want := range map[string]string{
		"# only a comment\n":                           "it has version 0, and dogtag reads version 1",
		"version = 2\n":                                "it has version 2, and dogtag reads version 1",
		"version = 1\nkinds = []\n":                    "it has an unknown key: kinds",
		"Version = 1\n":                                "it has an unknown key: Version",
		kind + "name = \"a\"\nPromise = \"b\"\n":       "it has an unknown key: kind.Promise",
		keep + "path = \"a\"\nreason = \"b\"\n":        "it has an unknown key: keep.reason",
		kind + "name = \"check\"\n":                    `the kind "check" has no promise`,
		kind + "name = \"hot\"\npromise = \"Runs.\"\n": `the kind "hot" is already in the standard`,
		keep + "path = \"a.ts\"\n":                     `the name to keep "a.ts" has no why`,
		keep + "path = \"a.ts\"\nwhy = \" \"\n":        `the name to keep "a.ts" has no why`,
		keep + "path = \"" + strings.Repeat("a*", 3000) + "\"\nwhy = \"Because.\"\n": "a name to keep has a path of 6000 characters, and at most 4096 are read",
		keep + "why = \"Because.\"\n":                    "a name to keep has no path",
		"version = 1\n[separators]\n\".java\" = \"_\"\n": `no language in the standard has the ending ".java"`,
		"version = 1\n[separators]\n\".go\" = \".\"\n":   `go reads names itself, so .go files keep "_"`,
		"version = 1\n[separators]\n\".rs\" = \"-\"\n":   `the separator for .rs is "-", and only "." and "_" are possible`,
		"version = \n":      "toml: ",
		"version = \"1\"\n": "toml: ",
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
