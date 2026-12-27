package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/whaaaley/dogtag/src/coverage"
)

// shown is how many folders the page lists.
const shown = 10

func printCoverage(stdout io.Writer, count coverage.Count, asJSON bool) error {
	if !asJSON {
		_, err := fmt.Fprint(stdout, coveragePage(count))
		return err
	}
	if count.Folders == nil {
		count.Folders = []coverage.Folder{}
	}
	for _, folder := range count.Folders {
		if !utf8.ValidString(folder.Path) {
			return fmt.Errorf("the folder %q is not valid UTF-8, which JSON cannot hold", folder.Path)
		}
	}
	lines := json.NewEncoder(stdout)
	lines.SetEscapeHTML(false)
	return lines.Encode(count)
}

func coveragePage(count coverage.Count) string {
	var page strings.Builder
	if count.Names == 0 {
		page.WriteString("No file here has an ending a listed language has\n")
	} else {
		fmt.Fprintf(&page, "%d%% of %d %s the standard (%d of %d)\n", count.Follow*100/count.Names, count.Names, one(count.Names, "name follows", "names follow"), count.Follow, count.Names)
	}
	if count.Follow > 0 {
		fmt.Fprintf(&page, "%d%% of those carry a tag (%d of %d)", count.Tagged*100/count.Follow, count.Tagged, count.Follow)
		if count.Tagged < count.Follow {
			page.WriteString(", and a name can't tell whether the others need one")
		}
		page.WriteString("\n")
	}
	if count.Kept > 0 {
		fmt.Fprintf(&page, "%d that %s in dogtag.toml\n", count.Kept, one(count.Kept, "doesn't follow is kept as it is", "don't follow are kept as they are"))
	}
	if count.Other > 0 {
		fmt.Fprintf(&page, "Not counted: %d %s whose ending no listed language has\n", count.Other, one(count.Other, "file", "files"))
	}
	if count.Wrong > 0 {
		fmt.Fprintf(&page, "\n%d %s to change, by folder:\n", count.Wrong, one(count.Wrong, "name", "names"))
		listFolders(&page, count)
	}
	return page.String()
}

func listFolders(page *strings.Builder, count coverage.Count) {
	first := count.Folders[:min(shown, len(count.Folders))]
	wide, wideNames, left := 0, 0, count.Wrong
	for _, folder := range first {
		wide = max(wide, len(fmt.Sprint(folder.Wrong)))
		wideNames = max(wideNames, len(fmt.Sprint(folder.Names)))
		left -= folder.Wrong
	}
	for _, folder := range first {
		fmt.Fprintf(page, "  %*d of %-*d  %s\n", wide, folder.Wrong, wideNames, folder.Names, plain(folder.Path))
	}
	if others := len(count.Folders) - len(first); others > 0 {
		fmt.Fprintf(page, "  and %d more in %d other %s\n", left, others, one(others, "folder", "folders"))
	}
}

// one gives the form of a word that goes with the number.
func one(number int, single, many string) string {
	if number == 1 {
		return single
	}
	return many
}
