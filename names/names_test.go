package names

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// hold checks one path against the plain check, and everything that is true of every answer.
func hold(t *testing.T, l *List, path string) {
	t.Helper()
	want := plain(l, path)
	kinds, err := l.Read(path)
	if right := err == nil; right != (want.right || !want.checked) {
		t.Fatalf("%s: the grammar says right is %t, and Read says %v", path, want.right, err)
	}
	if err == nil {
		if !slices.Equal(kinds, want.kinds) {
			t.Fatalf("%s: the grammar reads %q, and Read %q", path, want.kinds, kinds)
		}
		return
	}
	var failure *Failure
	if !errors.As(err, &failure) || failure.Reason == "" || failure.Error() != failure.Reason || failure.Next == "" {
		t.Fatalf("%s: %#v is no failure with a reason and a next step", path, err)
	}
	if failure.Name == "" {
		return
	}
	if _, err := l.Read(failure.Name); err != nil || !plain(l, failure.Name).right {
		t.Fatalf("%s: the name suggested, %s, is wrong too: %v", path, failure.Name, err)
	}
	if !strings.Contains(failure.Next, failure.Name[strings.LastIndex(failure.Name, "/")+1:]) {
		t.Fatalf("%s: %q leaves out the name %s", path, failure.Next, failure.Name)
	}
	if path[:strings.LastIndex(path, "/")+1] != failure.Name[:strings.LastIndex(failure.Name, "/")+1] {
		t.Fatalf("%s: %s moves the file to another folder", path, failure.Name)
	}
}

func TestExamples(t *testing.T) {
	l := Standard()
	try := func(path string, good bool) {
		t.Helper()
		if _, err := l.Read(path); (err == nil) != good {
			t.Errorf("%s: want right %t, got %v", path, good, err)
		}
		hold(t, l, path)
	}
	for _, kind := range l.Kinds {
		for _, path := range kind.Good {
			try(path, true)
			if kinds, _ := l.Read(path); !slices.Contains(kinds, kind.Name) {
				t.Errorf("%s holds the kinds %q, without its own %s", path, kinds, kind.Name)
			}
		}
		for _, path := range kind.Bad {
			try(path, false)
		}
	}
	for _, sample := range l.Samples {
		try(sample.Name, sample.Good)
		if kinds, err := l.Read(sample.Name); err == nil && !slices.Equal(kinds, sample.Kinds) {
			t.Errorf("%s: want the kinds %q, got %q", sample.Name, sample.Kinds, kinds)
		}
	}
}

func TestFailures(t *testing.T) {
	l := Standard()
	for path, want := range map[string]Failure{
		"src/read_edge_hot.go":       {`"hot" comes before "edge"`, "name it read_hot_edge.go", "src/read_hot_edge.go"},
		"read_test_linux_hot.go":     {`"linux" comes before "test"`, "name it read_hot_linux_test.go", "read_hot_linux_test.go"},
		"notes.router.schema.ts":     {`"router" and "schema" take the same place, and a name has one of them`, "keep the one that fits, or split the file", ""},
		"notes.test.test.ts":         {`"test" stands there twice`, "name it notes.test.ts", "notes.test.ts"},
		"retry.utils.ts":             {`"utils" is not a kind`, "name it retryUtils.ts, or say better what it does", "retryUtils.ts"},
		"retry.utils.test.ts":        {`"utils" is not a kind`, "name it retryUtils.test.ts, or say better what it does", "retryUtils.test.ts"},
		"date-time.utils.ts":         {`"utils" is not a kind`, "name it date-time-utils.ts, or say better what it does", "date-time-utils.ts"},
		"notes.Test.ts":              {`"Test" is not a kind`, "name it notes.test.ts, since kinds are lowercase", "notes.test.ts"},
		"x..$id.ts":                  {`two dots stand with nothing between them`, "take one of them out", ""},
		"edges/x._test.ts":           {`"test" stands behind "_", and .ts files use "."`, "name it x.test.ts", "edges/x.test.ts"},
		"edges/x.._test.ts":          {`"test" stands behind "_", and .ts files use "."`, "name it x.test.ts", "edges/x.test.ts"},
		"..ts":                       {`the name has no word of its own`, "put one before .ts", ""},
		"notes..ts":                  {`two dots stand with nothing between them`, "name it notes.ts", "notes.ts"},
		"notes.test.integration.ts":  {`"integration" is a kind only in the name of a test or fixture, and comes before it`, "name it notes.integration.test.ts", "notes.integration.test.ts"},
		"notes.live.ts":              {`"live" is a kind only in the name of a test or fixture, and comes before it`, "name it notesLive.ts, or say better what it does", "notesLive.ts"},
		"records.test.go":            {`"test" stands behind ".", and .go files use "_"`, "name it records_test.go", "records_test.go"},
		"notes_test.ts":              {`"test" stands behind "_", and .ts files use "."`, "name it notes.test.ts", "notes.test.ts"},
		"records.hot.test.go":        {`"test" stands behind ".", and .go files use "_"`, "name it records_hot_test.go", "records_hot_test.go"},
		"posts.$id.tsx":              {`"$id" is not a kind`, "take it out of the name, or list the name under [[keep]] in dogtag.toml", ""},
		"notes.schema.hot.router.ts": {`"hot" comes before "schema"`, "keep one kind of each place, in their order", ""},
		"edges/notes.test.db.ts":     {`"db" says what is outside, so it comes right after the name`, "name it notes.db.test.ts", "edges/notes.db.test.ts"},
		"edges/notes.big.db.ts":      {`"big" is not a kind`, "name it notesBig.db.ts, or say better what it does", "edges/notesBig.db.ts"},
	} {
		_, err := l.Read(path)
		var got *Failure
		if !errors.As(err, &got) || *got != want {
			t.Errorf("%s: got %+v, want %+v", path, err, want)
		}
	}
}

// Every combination of up to three words, each a kind, an ordinary word or nothing between two separators, behind either separator in every language, and of four behind the usual one in the two languages that differ most.
func TestEveryCombination(t *testing.T) {
	words := []string{"cache", ""}
	for _, kind := range Standard().Kinds {
		words = append(words, kind.Name)
	}
	try := func(folder string, language Language, separators string, most int) {
		t.Run(fmt.Sprintf("%s%s %d with %s", folder, language.Name, most, separators), func(t *testing.T) {
			t.Parallel()
			l := Standard()
			var add func(name string, left int)
			add = func(name string, left int) {
				hold(t, l, folder+name+language.Endings[len(language.Endings)-1])
				if left == 0 {
					return
				}
				for _, separator := range separators {
					for _, word := range words {
						add(name+string(separator)+word, left-1)
					}
				}
			}
			add("read", most)
		})
	}
	for _, language := range Standard().Languages {
		try("", language, "._", 3)
		try("edges/", language, "._", 3)
		if language.Name == "go" || language.Name == "typescript" {
			try("", language, language.Separator, 4)
		}
	}
}

func TestOwnKindsAndSeparators(t *testing.T) {
	l := Standard()
	if err := l.Add(Kind{Name: "check", Promise: "Looks for one mistake.", Languages: []string{"typescript"}}); err != nil {
		t.Fatal(err)
	}
	if err := l.Separate(".rs", "."); err != nil {
		t.Fatal(err)
	}
	for path, good := range map[string]bool{
		"loops.check.ts": true, "loops.check.test.ts": true, "loops.test.check.ts": false, "loops.check.schema.ts": false, "loops.check.rs": false,
		"read.test.rs": true, "read_test.rs": false, "read_test.go": true,
		"edges/loops.db.rs": true, "loops.db.rs": false,
	} {
		if _, err := l.Read(path); (err == nil) != good {
			t.Errorf("%s: want right %t, got %v", path, good, err)
		}
		hold(t, l, path)
	}
	if _, err := Standard().Read("loops.check.ts"); err == nil {
		t.Error("one project's kind reached another list")
	}
	if _, err := Standard().Read("read.test.rs"); err == nil {
		t.Error("one project's separator reached another list")
	}
}

func TestRefusedKindsAndSeparators(t *testing.T) {
	for want, kind := range map[string]Kind{
		`the kind "test" is already in the standard`:            {Name: "test", Promise: "Tests."},
		`the kind "check" has no promise`:                       {Name: "check", Promise: "  "},
		`the kind "Check" must be lowercase letters and digits`: {Name: "Check", Promise: "Checks."},
		`the kind "" must be lowercase letters and digits`:      {Promise: "Checks."},
		`the kind "a_b" must be lowercase letters and digits`:   {Name: "a_b", Promise: "Checks."},
		`the kind "check" names the place "front", which is not one of hot, edge, holds, runs, purpose, build, system, processor, test`: {Name: "check", Promise: "Checks.", Place: "front"},
		`the kind "check" names the language "java", which is not one of go, rust, c, python, ruby, typescript`:                         {Name: "check", Promise: "Checks.", Languages: []string{"java"}},
	} {
		if err := Standard().Add(kind); err == nil || err.Error() != want {
			t.Errorf("got %v, want %s", err, want)
		}
	}
	l := Standard()
	if err := errors.Join(l.Add(Kind{Name: "check", Promise: "Checks."})); err != nil {
		t.Fatal(err)
	}
	if err := l.Add(Kind{Name: "check", Promise: "Checks."}); err == nil || err.Error() != `the kind "check" is listed twice` {
		t.Errorf("a kind twice: %v", err)
	}
	if err := l.Separate(".go", "."); err == nil || err.Error() != `go reads names itself, so .go files keep "_"` {
		t.Errorf("a fixed separator: %v", err)
	}
	if err := l.Separate(".java", "_"); err == nil || err.Error() != `no language in the standard has the ending ".java"` {
		t.Errorf("an unknown ending: %v", err)
	}
	if err := l.Separate(".rs", "-"); err == nil || err.Error() != `the separator for .rs is "-", and only "." and "_" are possible` {
		t.Errorf("an unknown separator: %v", err)
	}
}

func FuzzCheck(f *testing.F) {
	for _, sample := range Standard().Samples {
		f.Add(sample.Name)
	}
	for _, path := range []string{"", "/", ".ts", ".d.ts", "..ts", "_.go", "_test.ts", "._test.ts", "._test.go", "__test.go", ".test.ts", ".eslintrc.js", "a/.go", "[...slug].ts", "edges/a..ts", "a_\xff_test.go", "edges/.a.b.test.ts", "README.md", "a.TEST.ts", "x._test.ts", "x_.test.go"} {
		f.Add(path)
	}
	l := Standard()
	f.Fuzz(func(t *testing.T, path string) { hold(t, l, path) })
}

func BenchmarkRead(b *testing.B) {
	l := Standard()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := l.Read("src/records/read_hot_edge_unix_test.go"); err != nil {
			b.Fatal(err)
		}
	}
}
