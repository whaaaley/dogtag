package coverage

import (
	"reflect"
	"slices"
	"testing"

	"github.com/whaaaley/dogtag/src/settings"
)

func count(t *testing.T, toml string, paths ...string) Count {
	t.Helper()
	rules, err := settings.Read([]byte(toml))
	if err != nil {
		t.Fatal(err)
	}
	return Of(slices.Values(paths), rules)
}

func TestOfCountsEachNameOnce(t *testing.T) {
	got := count(t, `version = 1
[[tag]]
name = "check"
promise = "Looks for one sort of mistake, and changes nothing."
[[keep]]
path = "kept/**"
why = "The router decides."
`,
		"LICENSE", "docs/a.edge.hot.md",
		"kept/a_edge_hot.go", "kept/b_hot.go",
		"names.check.ts", "plain.go", "read.go",
		"src/edges/notes.db.ts",                  // db is a free word there, and no tag
		"src/a_edge_hot.go", "src/a_edge_hot.go", // Git names a file in conflict once for each side
	)
	want := Count{Names: 7, Follow: 5, Tagged: 2, Kept: 1, Wrong: 1, Other: 2, Folders: []Folder{{Path: "src", Names: 1, Wrong: 1}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestOfPutsTheFolderWithTheMostToChangeFirst(t *testing.T) {
	got := count(t, "version = 1",
		"a_edge_hot.go",
		"big/a.go", "big/a_edge_hot.go", "big/b_edge_hot.go", "big/deep/a.go",
		"c/a_edge_hot.go", "c/b_edge_hot.go",
		"b/a_edge_hot.go", "b/b_edge_hot.go",
	).Folders
	want := []Folder{{"b", 2, 2}, {"c", 2, 2}, {"big", 3, 2}, {".", 1, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}
