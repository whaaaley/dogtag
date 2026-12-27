package cli

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const usage = "dogtag: usage: dogtag | dogtag --staged | dogtag <path>... | dogtag cov [--json] | dogtag --version | dogtag help\nnext: run dogtag help for the full usage\n"

func try(t *testing.T, code int, stdout, stderr string, args ...string) {
	t.Helper()
	var out, bad bytes.Buffer
	if got := Run(args, &out, &bad); got != code || out.String() != stdout || bad.String() != stderr {
		t.Errorf("dogtag %q: exit %d, stdout %q, stderr %q\nwant exit %d, stdout %q, stderr %q", args, got, out.String(), bad.String(), code, stdout, stderr)
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func gitDo(t *testing.T, args ...string) {
	t.Helper()
	args = append([]string{"-c", "user.name=a", "-c", "user.email=a@example.com", "-c", "core.hooksPath=", "-c", "commit.gpgsign=false", "-c", "maintenance.auto=false"}, args...)
	if said, err := exec.Command("git", args...).CombinedOutput(); err != nil {
		t.Fatalf("git %q: %v\n%s", args, err, said)
	}
}

// alone keeps Git away from any repository, index or settings of the person who runs the tests, which a hook hands on in its environment.
func alone(t *testing.T) {
	t.Helper()
	for _, one := range os.Environ() {
		if name, value, _ := strings.Cut(one, "="); strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			t.Setenv(name, value) // so that it comes back after the test
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
}

// repository moves the test into an empty one.
func repository(t *testing.T) {
	t.Helper()
	alone(t)
	t.Chdir(t.TempDir())
	gitDo(t, "init", "-q")
}

func TestNamesGiven(t *testing.T) {
	t.Chdir(t.TempDir())
	try(t, 0, "", "", "read_hot_edge.go")
	try(t, 0, "", "", "README.md", "./src/notes.test.ts")
	try(t, 1, "", "dogtag: read_edge_hot.go: \"hot\" comes before \"edge\"\nnext: name it read_hot_edge.go\n", "read_edge_hot.go")
	try(t, 1, "", "dogtag: a/records.test.go: \"test\" stands behind \".\", and .go files use \"_\"\nnext: name it records_test.go\ndogtag: b/retry.utils.ts: \"utils\" is not a tag\nnext: name it retryUtils.ts, or say better what it does\n", "a/records.test.go", "ok.go", "b/retry.utils.ts")
	try(t, 1, "", "dogtag: a\ufffd[2J\ufffd_edge_hot.go: \"hot\" comes before \"edge\"\nnext: name it a\ufffd[2J\ufffd_hot_edge.go\n", "a\x1b[2J\n_edge_hot.go")
	if err := os.Mkdir("src", 0o755); err != nil {
		t.Fatal(err)
	}
	try(t, 2, "", "dogtag: src is a folder\nnext: run dogtag inside it to check all its files, or name the files\n", "src")
}

func TestUsage(t *testing.T) {
	t.Chdir(t.TempDir())
	try(t, 0, page, "", "help")
	try(t, 0, page, "", "--help")
	try(t, 0, "dogtag (devel)\n", "", "--version")
	try(t, 0, "dogtag (devel)\n", "", "-v")
	try(t, 2, "", usage, "--what")
	try(t, 2, "", usage, "--staged", "a.go")
	try(t, 2, "", usage, "a.go", "--staged")
	try(t, 2, "", usage, "")
	try(t, 2, "", usage, "cov", "--staged")
	try(t, 2, "", usage, "cov", "a.go")
	try(t, 2, "", usage, "cov", "--json", "a.go")
	try(t, 2, "", usage, "coverage", "a.go")
	try(t, 2, "", usage, "--json")
	try(t, 2, "", usage, "--json", "cov")
	try(t, 0, "", "", "./cov", "./coverage")
}

func TestReadmeHoldsTheUsagePage(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ReplaceAll(string(readme), "\r\n", "\n"), "```\n"+page+"```\n") {
		t.Error("README.md shows another usage page than dogtag help")
	}
}

func TestTrackedFiles(t *testing.T) {
	repository(t)
	try(t, 0, "", "")
	write(t, "src/read_hot.go", "")
	write(t, "src/größe_edge_hot.go", "")
	write(t, "untracked_edge_hot.go", "")
	write(t, "beside_edge_hot.go", "")
	gitDo(t, "add", "src", "beside_edge_hot.go")
	wrong := "größe_edge_hot.go: \"hot\" comes before \"edge\"\nnext: name it größe_hot_edge.go\n"
	all := "dogtag: beside_edge_hot.go: \"hot\" comes before \"edge\"\nnext: name it beside_hot_edge.go\ndogtag: src/" + wrong
	try(t, 1, "", all)
	gitDo(t, "commit", "-qm", "first")
	try(t, 1, "", all)
	t.Chdir("src")
	try(t, 1, "", "dogtag: "+wrong)
}

func TestCoverage(t *testing.T) {
	repository(t)
	try(t, 0, "No file here has an ending a listed language has\n", "", "cov")
	try(t, 0, `{"names":0,"follow":0,"tagged":0,"kept":0,"wrong":0,"other":0,"folders":[]}`+"\n", "", "cov", "--json")
	write(t, "README.md", "")
	gitDo(t, "add", ".")
	try(t, 0, "No file here has an ending a listed language has\nNot counted: 1 file whose ending no listed language has\n", "", "cov")

	write(t, "dogtag.toml", "version = 1\n[[keep]]\npath = \"routes/**\"\nwhy = \"The router decides.\"\n")
	write(t, "read.go", "")
	write(t, "read_hot.go", "")
	write(t, "routes/user_edge_hot.go", "")
	write(t, "routes/user.go", "")
	write(t, "src/deep/read_edge_hot.go", "")
	write(t, "src/read_edge_hot.go", "")
	write(t, "untracked_edge_hot.go", "")
	gitDo(t, "add", "README.md", "dogtag.toml", "read.go", "read_hot.go", "routes", "src")
	try(t, 0, `50% of 6 names follow the standard (3 of 6)
33% of those carry a tag (1 of 3), and a name can't tell whether the others need one
1 that doesn't follow is kept as it is in dogtag.toml
Not counted: 2 files whose ending no listed language has

2 names to change, by folder:
  1 of 1  src
  1 of 1  src/deep
`, "", "cov")
	try(t, 0, `{"names":6,"follow":3,"tagged":1,"kept":1,"wrong":2,"other":2,"folders":[{"path":"src","names":1,"wrong":1},{"path":"src/deep","names":1,"wrong":1}]}`+"\n", "", "cov", "--json")

	write(t, "dogtag.toml", "version = 2\n")
	try(t, 2, "", "dogtag: dogtag.toml: it has version 2, and dogtag reads version 1\nnext: fix dogtag.toml, then run dogtag again\n", "cov")
}

func TestCoverageByItsWholeWord(t *testing.T) {
	repository(t)
	write(t, "read.go", "")
	gitDo(t, "add", ".")
	for _, more := range [][]string{nil, {"--json"}} {
		var short, whole, bad bytes.Buffer
		if code := Run(append([]string{"cov"}, more...), &short, &bad) + Run(append([]string{"coverage"}, more...), &whole, &bad); code != 0 || short.Len() == 0 || short.String() != whole.String() || bad.Len() != 0 {
			t.Errorf("%q: exits %d, cov prints %q, coverage %q, stderr %q", more, code, short.String(), whole.String(), bad.String())
		}
	}
}

func TestCoverageAsJSONHoldsEveryFolder(t *testing.T) {
	repository(t)
	var want []string
	for i := range 12 {
		folder := fmt.Sprintf("folder%02d", i+1)
		write(t, folder+"/read_edge_hot.go", "")
		want = append(want, `{"path":"`+folder+`","names":1,"wrong":1}`)
	}
	gitDo(t, "add", ".")
	try(t, 0, `{"names":12,"follow":0,"tagged":0,"kept":0,"wrong":12,"other":0,"folders":[`+strings.Join(want, ",")+"]}\n", "", "cov", "--json")
}

func TestCoverageThatCannotBePrintedExits2(t *testing.T) {
	repository(t)
	write(t, "read.go", "")
	gitDo(t, "add", ".")
	for _, args := range [][]string{{"cov"}, {"cov", "--json"}} {
		var bad bytes.Buffer
		if code := Run(args, fullDisk{}, &bad); code != 2 || bad.String() != "dogtag: coverage: no space left on device\nnext: mend what the line above names, then run dogtag cov again\n" {
			t.Errorf("%q: exit %d, stderr %q", args, code, bad.String())
		}
	}
}

func TestCoverageOutsideARepository(t *testing.T) {
	alone(t)
	t.Chdir(t.TempDir())
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(t.TempDir()))
	t.Setenv("LC_ALL", "C")
	var out, bad bytes.Buffer
	if code := Run([]string{"cov", "--json"}, &out, &bad); code != 2 || out.Len() != 0 || !strings.HasPrefix(bad.String(), "dogtag: git: fatal: not a git repository") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), bad.String())
	}
}

func TestStagedFiles(t *testing.T) {
	repository(t)
	write(t, "old_edge_hot.go", "package old\n")
	write(t, "moved.go", strings.Repeat("a line that git knows again\n", 20))
	gitDo(t, "add", ".")
	try(t, 1, "", "dogtag: old_edge_hot.go: \"hot\" comes before \"edge\"\nnext: name it old_hot_edge.go\n", "--staged")
	gitDo(t, "commit", "-qm", "first")
	write(t, "old_edge_hot.go", "package changed\n")
	gitDo(t, "add", ".")
	try(t, 0, "", "", "--staged")
	gitDo(t, "mv", "moved.go", "moved.test.go")
	gitDo(t, "rm", "-qf", "old_edge_hot.go")
	try(t, 1, "", "dogtag: moved.test.go: \"test\" stands behind \".\", and .go files use \"_\"\nnext: name it moved_test.go\n", "--staged")
}

func TestStagedCopies(t *testing.T) {
	repository(t)
	gitDo(t, "config", "diff.renames", "copies")
	write(t, "one.go", strings.Repeat("a line that git knows again\n", 20))
	gitDo(t, "add", ".")
	gitDo(t, "commit", "-qm", "first")
	write(t, "one.test.go", strings.Repeat("a line that git knows again\n", 20))
	write(t, "one.go", strings.Repeat("a line that git knows again\n", 20)+"and one more\n")
	gitDo(t, "add", ".")
	if said, err := exec.Command("git", "diff", "--cached", "--name-status").Output(); err != nil || !strings.Contains(string(said), "C100\tone.go\tone.test.go") {
		t.Fatalf("git sees no copy: %v\n%s", err, said)
	}
	try(t, 1, "", "dogtag: one.test.go: \"test\" stands behind \".\", and .go files use \"_\"\nnext: name it one_test.go\n", "--staged")
}

func TestOutsideARepository(t *testing.T) {
	alone(t)
	t.Chdir(t.TempDir())
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(t.TempDir()))
	t.Setenv("LC_ALL", "C")
	var out, bad bytes.Buffer
	if code := Run(nil, &out, &bad); code != 2 || !strings.HasPrefix(bad.String(), "dogtag: git: fatal: not a git repository") || !strings.HasSuffix(bad.String(), "\nnext: run dogtag in a Git repository, or name the files to check\n") {
		t.Errorf("exit %d, stderr %q", code, bad.String())
	}
}

func TestSettings(t *testing.T) {
	t.Chdir(t.TempDir())
	write(t, "dogtag.toml", "version = 1\n[[tag]]\nname = \"check\"\npromise = \"Looks for one mistake.\"\n[[keep]]\npath = \"routes/**\"\nwhy = \"The router reads them.\"\n")
	try(t, 0, "", "", "loops.check.ts", "routes/posts.$id.tsx")
	for path, code := range map[string]int{"routes/posts.$id.tsx": 0, "other/posts.$id.tsx": 1} {
		whole, err := filepath.Abs(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := Run([]string{whole}, &bytes.Buffer{}, &bytes.Buffer{}); got != code {
			t.Errorf("%s: exit %d, want %d", whole, got, code)
		}
	}
	write(t, "dogtag.toml", "version = 2\n")
	try(t, 2, "", "dogtag: dogtag.toml: it has version 2, and dogtag reads version 1\nnext: fix dogtag.toml, then run dogtag again\n", "a.go")
	if err := os.Remove("dogtag.toml"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("dogtag.toml", 0o755); err != nil {
		t.Fatal(err)
	}
	if code := Run([]string{"a.go"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 2 {
		t.Errorf("settings that can't be read: exit %d, want 2", code)
	}
}

func TestWithoutGit(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	try(t, 2, "", "dogtag: exec: \"git\": executable file not found in "+pathName()+"\nnext: install Git, or name the files to check\n")
	try(t, 0, "", "", "read_hot.go")
}

// pathName is how Go calls the list of program folders on this system.
func pathName() string {
	if runtime.GOOS == "windows" {
		return "%PATH%"
	}
	return "$PATH"
}
