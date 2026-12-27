package names

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The list is written twice, for programs in standard.json and for people in the specification, which is also the website.
func TestSpecificationMatchesTheList(t *testing.T) {
	text, err := os.ReadFile("../docs/specification.md")
	if err != nil {
		t.Fatal(err)
	}
	l := Standard()
	// Tags of one row share a sentence, so theirs stands here.
	shared := map[string]string{
		"Built with C code. Built without C code.":                "Built with C code, or without it",
		"Built for Linux. Built for macOS. Built for Windows.":    "Built for Linux, macOS or Windows",
		"Built for amd64 processors. Built for arm64 processors.": "Built for that processor",
	}
	limits := map[string]string{"": "", "typescript": "", "go": ". Go only", "go rust c": ". Go, Rust and C", "go rust c python ruby": ". In TypeScript it is the folder edges"}
	languages := map[string]string{"Go": "go", "Rust": "rust", "C": "c", "Python": "python", "Ruby": "ruby", "TypeScript, with JavaScript and Vue": "typescript"}
	section, tags, named, folders := "", []string{}, []string{}, []string{}
	where := map[string]string{"any": "anywhere", "outside": "outside src", "inside": "inside src or lib"}
	for line := range strings.Lines(string(text)) {
		if heading, ok := strings.CutPrefix(line, "#"); ok {
			section = strings.TrimSpace(strings.TrimLeft(heading, "#"))
		}
		cells := strings.Split(strings.Trim(strings.ReplaceAll(line, "`", ""), "| \n"), " | ")
		if !strings.HasPrefix(line, "|") || len(cells) != 3 || strings.HasPrefix(line, "| ---") {
			continue
		}
		switch section {
		case "Grammar":
			if cells[0] == "Language" {
				continue
			}
			named = append(named, languages[cells[0]])
			at := slices.IndexFunc(l.Languages, func(language Language) bool { return language.Name == languages[cells[0]] })
			if at < 0 || l.Languages[at].Separator != cells[1] || strings.Join(l.Languages[at].Endings, ", ") != cells[2] {
				t.Errorf("the list says otherwise than the row %q", cells)
			}
		case "Folders":
			if cells[0] == "Where" {
				continue
			}
			folders = append(folders, cells[1])
			at := slices.IndexFunc(l.Folders, func(folder Folder) bool { return folder.Name == cells[1] })
			if at < 0 || where[l.Folders[at].Where] != cells[0] || l.Folders[at].Promise != cells[2]+"." {
				t.Errorf("the list says otherwise than the row %q", cells)
			}
		case "Tags for every language", "Tags for the web":
			if cells[0] == "Place" {
				continue
			}
			var promises []string
			first, _ := l.tag(strings.Split(cells[1], ", ")[0])
			limit, known := limits[strings.Join(first.Languages, " ")]
			if !known {
				t.Errorf("%s is for the languages %q, which this test has no words for", first.Name, first.Languages)
			}
			for _, name := range strings.Split(cells[1], ", ") {
				tag, _ := l.tag(name)
				if tag.Place != cells[0] {
					t.Errorf("%s stands at the place %q in the list, and at %q in the specification", name, tag.Place, cells[0])
				}
				if web := slices.Equal(tag.Languages, []string{"typescript"}); web != (section == "Tags for the web") {
					t.Errorf("%s is for the languages %q in the list, and stands under %q", name, tag.Languages, section)
				}
				if !slices.Equal(tag.Languages, first.Languages) {
					t.Errorf("%s and %s share a row, and are for the languages %q and %q", first.Name, name, first.Languages, tag.Languages)
				}
				promises = append(promises, tag.Promise)
				tags = append(tags, name)
			}
			want := strings.Join(promises, " ")
			if len(promises) > 1 {
				want = shared[want]
			}
			if want = strings.TrimSuffix(want, ".") + limit; want != cells[2] {
				t.Errorf("%s: the list says %q, and the specification %q", cells[1], want, cells[2])
			}
		}
	}
	for _, tag := range l.Tags {
		if !slices.Contains(tags, tag.Name) {
			t.Errorf("the specification leaves out %s", tag.Name)
		}
	}
	for _, folder := range l.Folders {
		if !slices.Contains(folders, folder.Name) || where[folder.Where] == "" {
			t.Errorf("the specification leaves out the folder %s", folder.Name)
		}
		// Rules 13 and 14 name the folders they are for.
		for _, rule := range []struct {
			start string
			holds bool
		}{{"13. ", folder.Apart}, {"14. ", folder.NoCode}} {
			_, text, _ := strings.Cut(string(text), "\n"+rule.start)
			text, _, _ = strings.Cut(text, "\n")
			if strings.Contains(text, "`"+folder.Name+"`") != rule.holds {
				t.Errorf("rule %sand the list disagree on %s", rule.start, folder.Name)
			}
		}
	}
	if len(tags) != len(l.Tags) || len(folders) != len(l.Folders) || len(named) != len(l.Languages) {
		t.Errorf("the specification has %d tags, %d languages and %d folders, and the list %d, %d and %d", len(tags), len(named), len(folders), len(l.Tags), len(l.Languages), len(l.Folders))
	}
}
