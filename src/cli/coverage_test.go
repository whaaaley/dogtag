package cli

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/whaaaley/dogtag/src/coverage"
)

func TestCoveragePageIsTheReadmesExample(t *testing.T) {
	want := `87% of 412 names follow the standard (359 of 412)
31% of those carry a tag (112 of 359), and a name can't tell whether the others need one
4 that don't follow are kept as they are in dogtag.toml
Not counted: 96 files whose ending no listed language has

49 names to change, by folder:
  31 of 60  src/routes
  12 of 30  src/edges
   6 of 41  src
`
	got := coveragePage(coverage.Count{Names: 412, Follow: 359, Tagged: 112, Kept: 4, Wrong: 49, Other: 96, Folders: []coverage.Folder{{Path: "src/routes", Names: 60, Wrong: 31}, {Path: "src/edges", Names: 30, Wrong: 12}, {Path: "src", Names: 41, Wrong: 6}}})
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestCoveragePageLeavesOutWhatIsNothing(t *testing.T) {
	for want, count := range map[string]coverage.Count{
		"100% of 1 name follows the standard (1 of 1)\n0% of those carry a tag (0 of 1), and a name can't tell whether the others need one\n":                       {Names: 1, Follow: 1},
		"99% of 1000 names follow the standard (999 of 1000)\n100% of those carry a tag (999 of 999)\n\n1 name to change, by folder:\n  1 of 1  a\ufffd\ufffd[2J\n": {Names: 1000, Follow: 999, Tagged: 999, Wrong: 1, Folders: []coverage.Folder{{Path: "a\n\x1b[2J", Names: 1, Wrong: 1}}},
		"0% of 1 name follows the standard (0 of 1)\n1 that doesn't follow is kept as it is in dogtag.toml\n":                                                       {Names: 1, Kept: 1},
	} {
		if got := coveragePage(count); got != want {
			t.Errorf("got\n%s\nwant\n%s", got, want)
		}
	}
}

func TestCoveragePageShowsTheTenWorstFolders(t *testing.T) {
	page := func(folders int) string {
		var count coverage.Count
		for i := range folders {
			wrong := folders - i // so each folder has a number of its own, the worst first
			count.Folders = append(count.Folders, coverage.Folder{Path: fmt.Sprintf("folder%d", i+1), Names: 20, Wrong: wrong})
			count.Names, count.Wrong = count.Names+20, count.Wrong+wrong
		}
		count.Follow = count.Names - count.Wrong
		_, list, _ := strings.Cut(coveragePage(count), "by folder:\n")
		return list
	}
	rows := func(worst int) string {
		var list strings.Builder
		for i := range 10 {
			fmt.Fprintf(&list, "  %2d of 20  folder%d\n", worst-i, i+1)
		}
		return list.String()
	}
	for folders, want := range map[int]string{
		10: rows(10),
		11: rows(11) + "  and 1 more in 1 other folder\n",
		12: rows(12) + "  and 3 more in 2 other folders\n",
	} {
		if got := page(folders); got != want {
			t.Errorf("%d folders: got\n%s\nwant\n%s", folders, got, want)
		}
	}
}

type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) { return 0, errors.New("no space left on device") }

func TestCoverageThatCannotBeWrittenIsAnError(t *testing.T) {
	for _, asJSON := range []bool{false, true} {
		if err := printCoverage(fullDisk{}, coverage.Count{Names: 1, Follow: 1}, asJSON); err == nil || err.Error() != "no space left on device" {
			t.Errorf("as JSON %v: error %v", asJSON, err)
		}
	}
}

func TestCoverageAsJSONRefusesAFolderItCannotName(t *testing.T) {
	var out strings.Builder
	count := coverage.Count{Names: 1, Wrong: 1, Folders: []coverage.Folder{{Path: "a\xff", Names: 1, Wrong: 1}}}
	if err := printCoverage(&out, count, true); err == nil || err.Error() != `the folder "a\xff" is not valid UTF-8, which JSON cannot hold` || out.Len() != 0 {
		t.Errorf("error %v, stdout %q", err, out.String())
	}
	if err := printCoverage(&out, count, false); err != nil {
		t.Errorf("the page has error %v", err)
	}
}
