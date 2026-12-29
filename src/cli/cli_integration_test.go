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

func TestFolders(t *testing.T) {
	repository(t)
	write(t, "docs/read_edge_hot.go", "")
	write(t, "docs/usage.md", "")
	write(t, "services/worker.ts", "")
	write(t, "src/edges/notes.db.ts", "")
	write(t, "src/scripts/run.ts", "")
	gitDo(t, "add", ".")
	docs := "dogtag: docs/read_edge_hot.go: \"hot\" comes before \"edge\"\nnext: name it read_hot_edge.go\ndogtag: docs/read_edge_hot.go: \"docs\" holds no code\nnext: move the file out of it, or list it under [[keep]] in dogtag.toml\n"
	loose := "dogtag: services/worker.ts: the file lies loose in \"services\", which has a folder for each thing\nnext: move it into a folder of its own there\n"
	inside := "scripts/run.ts: the folder \"scripts\" stands inside src\nnext: move it out of src, or give it another name\n"
	try(t, 1, "", docs+loose+"dogtag: src/"+inside)
	try(t, 1, "", docs+loose+"dogtag: src/"+inside, "--staged")
	try(t, 0, `{"names":4,"follow":1,"tagged":0,"kept":0,"wrong":3,"other":1,"folders":[{"path":"docs","names":1,"wrong":1},{"path":"services","names":1,"wrong":1},{"path":"src/scripts","names":1,"wrong":1}]}`+"\n", "", "cov", "--json")
	whole, err := filepath.Abs("services/worker.ts")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir("src")
	try(t, 1, "", "dogtag: "+inside)
	try(t, 1, "", "dogtag: "+inside, "--staged")
	try(t, 1, "", strings.Replace(loose, "services/worker.ts", "../services/worker.ts", 1), "edges/new.db.ts", whole)
	t.Chdir("edges")
	try(t, 0, "", "")
}

// Git looks where a folder really is, however the shell came there.
func TestFoldersThroughALink(t *testing.T) {
	repository(t)
	write(t, "src/edges/notes.db.ts", "")
	write(t, "src/scripts/run.ts", "")
	gitDo(t, "add", ".")
	link := filepath.Join(t.TempDir(), "link")
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	// The temporary folder may lie behind a link itself, as on macOS.
	really, err := filepath.EvalSymlinks(here)
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(really, "src")
	if err := os.Symlink(src, link); err != nil {
		t.Skip("no links here:", err)
	}
	t.Chdir(link)
	refused := "dogtag: scripts/run.ts: the folder \"scripts\" stands inside src\nnext: move it out of src, or give it another name\n"
	try(t, 1, "", refused)
	try(t, 1, "", refused, filepath.Join(link, "scripts/run.ts"))
	try(t, 1, "", refused, filepath.Join(src, "scripts/run.ts"))
	t.Chdir("edges")
	try(t, 0, "", "")
	try(t, 0, "", "", "notes.db.ts")

	// Through a link to the project itself, a whole path may name it either way.
	link = filepath.Join(t.TempDir(), "project")
	root := filepath.Dir(src)
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(link, "src"))
	refused = "dogtag: ../docs/build.ts: \"docs\" holds no code\nnext: move the file out of it, or list it under [[keep]] in dogtag.toml\n"
	try(t, 1, "", refused, filepath.Join(link, "docs/build.ts"))
	try(t, 1, "", refused, filepath.Join(root, "docs/build.ts"))
	// So does another link, which the shell didn't come by.
	other := filepath.Join(t.TempDir(), "other")
	if err := os.Symlink(root, other); err != nil {
		t.Fatal(err)
	}
	try(t, 1, "", refused, filepath.Join(other, "docs/build.ts"))
	try(t, 0, "", "", filepath.Join(other, "src/edges/notes.db.ts"))

	// A link that bears the folder's own name says nothing of what lies beside it.
	link = filepath.Join(t.TempDir(), "src")
	if err := os.Symlink(src, link); err != nil {
		t.Fatal(err)
	}
	t.Chdir(link)
	try(t, 0, "", "", filepath.Join(filepath.Dir(link), "docs/build.ts"))
	try(t, 1, "", refused, filepath.Join(root, "docs/build.ts"))
}

// A path below the project is read as it is written, whole or short, and from any folder.
func TestLinkInsideTheProjectKeepsItsName(t *testing.T) {
	repository(t)
	write(t, "docs/usage.md", "")
	write(t, "src/read.ts", "")
	if err := os.Symlink("docs", "text"); err != nil {
		t.Skip("no links here:", err)
	}
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(root, alias); err != nil {
		t.Fatal(err)
	}
	for _, from := range []string{root, alias} {
		for _, by := range []string{root, alias} {
			t.Chdir(from)
			try(t, 0, "", "", "text/build.ts", filepath.Join(by, "text/build.ts"))
			t.Chdir(filepath.Join(from, "src"))
			try(t, 0, "", "", "../text/build.ts", filepath.Join(by, "text/build.ts"))
		}
	}
	// In the link itself Git says the folder is docs, and so it is for a short name. The whole path has its one answer there too.
	t.Chdir(filepath.Join(root, "text"))
	try(t, 1, "", "dogtag: build.ts: \"docs\" holds no code\nnext: move the file out of it, or list it under [[keep]] in dogtag.toml\n", "build.ts")
	for _, by := range []string{root, alias} {
		try(t, 0, "", "", filepath.Join(by, "text/build.ts"))
	}
}

// Git passes over an empty .git, so what lies above the current folder is no project.
func TestEmptyGitFolderIsNoProject(t *testing.T) {
	alone(t)
	t.Chdir(t.TempDir())
	write(t, "src/read.ts", "")
	if err := os.Mkdir(".git", 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir("src")
	try(t, 0, "", "", "scripts/run.ts")
	t.Chdir("..")
	gitDo(t, "init", "-q")
	t.Chdir("src")
	try(t, 1, "", "dogtag: scripts/run.ts: the folder \"scripts\" stands inside src\nnext: move it out of src, or give it another name\n", "scripts/run.ts")
}

// A .git that can't be looked at leaves open where the project begins.
func TestRootThatCannotBeRead(t *testing.T) {
	alone(t)
	t.Chdir(t.TempDir())
	if err := os.Symlink(".git", ".git"); err != nil {
		t.Skip("no links here:", err)
	}
	var out, bad bytes.Buffer
	if code := Run([]string{"src/read.go"}, &out, &bad); code != 2 || out.Len() != 0 || !strings.Contains(bad.String(), ".git") || !strings.HasSuffix(bad.String(), "\nnext: make the current folder and those above it readable, then run dogtag again\n") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), bad.String())
	}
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

// The settings of a project count in each folder of it. The nearest file does, from the folder dogtag runs in up to the root.
func TestSettingsBelowTheRoot(t *testing.T) {
	repository(t)
	write(t, "dogtag.toml", "version = 1\n[[tag]]\nname = \"check\"\npromise = \"Looks for one mistake.\"\n[[keep]]\npath = \"src/routes/**\"\nwhy = \"The router reads them.\"\n")
	for _, path := range []string{"src/routes/a.utils.ts", "src/other/b.utils.ts", "src/other/loops.check.ts"} {
		write(t, path, "")
	}
	gitDo(t, "add", ".")
	other := "dogtag: b.utils.ts: \"utils\" is not a tag\nnext: name it bUtils.ts, or say better what it does\n"
	t.Chdir("src/routes")
	try(t, 0, "", "")
	try(t, 0, "", "", "--staged")
	try(t, 0, "", "", "a.utils.ts", "../routes/a.utils.ts")
	t.Chdir("../other")
	try(t, 1, "", other)
	try(t, 0, "", "", "../routes/a.utils.ts")
	write(t, "dogtag.toml", "version = 1\n[[keep]]\npath = \"b.*\"\nwhy = \"Another tool names it.\"\n")
	try(t, 0, "", "", "b.utils.ts")
	try(t, 1, "", "dogtag: loops.check.ts: \"check\" is not a tag\nnext: name it loopsCheck.ts, or say better what it does\n", "loops.check.ts")
	t.Chdir("../routes")
	write(t, "../../dogtag.toml", "version = 2\n")
	try(t, 2, "", "dogtag: ../../dogtag.toml: it has version 2, and dogtag reads version 1\nnext: fix ../../dogtag.toml, then run dogtag again\n")
}

// A file above the repository is another project's.
func TestSettingsAboveTheRootDoNotCount(t *testing.T) {
	alone(t)
	t.Chdir(t.TempDir())
	write(t, "dogtag.toml", "version = 2\n")
	write(t, "app/src/read.go", "")
	t.Chdir("app")
	gitDo(t, "init", "-q")
	try(t, 0, "", "", "src/read.go")
	t.Chdir("src")
	try(t, 0, "", "", "read.go")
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
