<h1 align="center"><picture><source media="(prefers-color-scheme: light)" srcset="assets/dogtag-header-light.svg"><img src="assets/dogtag-header.svg" alt="dogtag (n.): a small metal tag worn around the neck that says who the wearer is."></picture></h1>

<p align="center">
  <a href="https://github.com/whaaaley/dogtag/actions/workflows/release.yaml"><img src="https://github.com/whaaaley/dogtag/actions/workflows/release.yaml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/whaaaley/dogtag"><img src="https://pkg.go.dev/badge/github.com/whaaaley/dogtag.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-blue" alt="License: MIT"></a>
</p>

**Conventional Files: file names that say what a file is, checked before they land.**

Conventional Files is for file names what [Conventional Commits](https://www.conventionalcommits.org/) is for commit messages.
A name such as `read_hot.go` or `notes.router.test.ts` says what the file is and what it promises, before anyone opens it.

Dogtag is a simple file tree validator for it.
It refuses a name or folder that breaks the [specification](docs/specification.md), and says what to do.
It reads names, never what is in a file: to hold the contents to what the name says, use [canon](https://github.com/whaaaley/canon) beside it, whose rules can be aimed at names.

## Quick start

### Install

With [Go](https://go.dev/dl/) 1.27.4 or later, run:

```sh
go install github.com/whaaaley/dogtag@latest
dogtag --version
```

If the second line says `command not found`, add Go's bin folder, usually `~/go/bin`, to your `PATH`.

#### Without Go

[Download dogtag](https://github.com/whaaaley/dogtag/releases/latest) for your system. These programs are [unsigned](docs/reference.md#common-problems).

Rename it `dogtag` (`dogtag.exe` on Windows). On Linux and Mac, run:

```sh
chmod +x dogtag
```

Move it to a folder on your `PATH`.

### First run

```sh
dogtag read_edge_hot.go
# dogtag: read_edge_hot.go: "hot" comes before "edge"
# next: name it read_hot_edge.go

dogtag read_hot_edge.go
# prints nothing and exits 0
```

At the root of a Git repository, `dogtag` alone checks the name of every file Git tracks, and `dogtag cov` prints how many of them follow the standard.

### Check every commit

To check each new file as it is committed, write this as `.hooks/pre-commit`, and make it executable:

```sh
#!/bin/sh
exec dogtag --staged
```

Then run `git config core.hooksPath .hooks` in each clone.
Only added, copied and renamed files are checked there, so a project can start today and rename its older files when it likes.

[Start here](docs/start.md) goes on from there, and leads to everything else dogtag can do.

## Background

A coding agent sees a file's name long before its code, and often instead of it.
A name that says "this runs often" or "this reaches outside the program" tells it which rules hold there, and lets a linter aim at just those files.

That works only while every name keeps to one list, so dogtag refuses the others as they are added.

It is inspired by Lauren Tan (poteto), who spoke on Syntax about putting context into file names: [Poteto's secret to quality AI Code, from 12:20](https://www.youtube.com/watch?v=oUxt3qG3QvE&t=740s).

## Usage

`dogtag help` prints this page, and `dogtag --help` prints the same.

```
NAME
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
```

## What it does

A name is a word of its own, then its tags, then the language's ending:

```
                               Go, Rust, C, Python, Ruby  TypeScript, JavaScript, Vue
Runs often                     match_hot.go               match.hot.ts
A test                         match_test.go              match.test.ts
A test against the real thing  match_integration_test.go  match.integration.test.ts
```

The separator follows the language, and the order of the tags is the same everywhere.
Some tags are for every language. Others are for one or a few, such as `router` for TypeScript and `cgo` for Go, and are ordinary words elsewhere.

[The specification](docs/specification.md), which is also [the website](https://whaaaley.github.io/dogtag/), lists every tag with its promise, and [names/standard.json](names/standard.json) holds the same list for programs.

Dogtag refuses:

- **Tags out of order.** `read_edge_hot.go` becomes `read_hot_edge.go`.
- **Two tags of the same place.** `notes.router.schema.ts` holds two things, so it is two files.
- **A word that is no tag, where a dot joins the parts.** `retry.utils.ts` becomes `retryUtils.ts`, or better a name that says more. Where `_` joins them it also joins ordinary words, so `read_cache.go` passes.
- **A tag behind another language's separator.** `records.test.go` becomes `records_test.go`.

It suggests a name only when that name would pass.

Below a folder called `edges`, `clients`, `consumers`, `scheduled` or `workflows`, one word after the name may say what is outside, such as `src/edges/notes.db.ts`.
A folder that only bears such a name, as a service called edges in `services/edges` does, or one below a folder that begins with a dot, doesn't count there.

### Folders

A folder may have any name.
The specification lists a few names, such as `services`, `docs` and `edges`, and says for each what it is for and where it stands.
For a file with a listed ending, dogtag refuses:

- **A listed folder in the wrong place.** `src/scripts/release.ts`, since `scripts` stands outside `src`, and `core/runtime.ts`, since `core` stands inside `src` or `lib`.
- **A loose file where each thing has a folder.** `services/worker.ts` belongs in `services/worker/`.
- **Code among texts and pictures.** `docs/build.ts` and `assets/draw.ts`, but not `docs/.vitepress/config.ts`, since a folder that begins with a dot belongs to a tool.

```sh
dogtag docs/read_edge_hot.go
# dogtag: docs/read_edge_hot.go: "hot" comes before "edge"
# next: name it read_hot_edge.go
# dogtag: docs/read_edge_hot.go: "docs" holds no code
# next: move the file out of it, or list it under [[keep]] in dogtag.toml
```

- A file with a wrong name in a wrong folder gets both lines. Of its folders, only the first fault from the root on is named, so one line is enough to begin with.
- Folders are read from the repository's root, also when dogtag runs in a folder below it. Outside a repository they are read from the current folder, and a path that leads above it has none to judge.
- A path is read as it is written: dogtag doesn't look where a link inside the repository leads, and `..` takes back the folder written before it.
- A folder directly inside `services`, `crates`, `cmd`, `packages`, `third_party`, `tools` or `domains` has a name of its own, so `services/docs/config.ts` passes.
- Nothing below a folder that begins with a dot, such as `.github`, is held to these rules.

### Coverage

`dogtag cov` says how much of a project follows the standard, here for a made-up one:

```
87% of 412 names follow the standard (359 of 412)
31% of those carry a tag (112 of 359), and a name can't tell whether the others need one
4 that don't follow are kept as they are in dogtag.toml
Not counted: 96 files whose ending no listed language has

49 names to change, by folder:
  31 of 60  src/routes
  12 of 30  src/edges
   6 of 41  src
```

The percent is of the files whose ending a listed language has, and it exits 0 whatever the share is.
To see what is wrong with each name to change, run `dogtag`.
[What dogtag cov counts](docs/reference.md#what-dogtag-cov-counts) says how each number is made, and shows `dogtag cov --json`.

### dogtag.toml

Dogtag reads the nearest `dogtag.toml`, from the current folder up to the repository's root.
The file is optional, and so is every part but `version`:

```toml
version = 1

# A tag of the project's own needs a promise.
[[tag]]
name = "check"
promise = "Looks for one sort of mistake, and changes nothing."
languages = ["typescript"]
place = "holds"

# Another separator for one ending, "." or "_".
[separators]
".rs" = "."

# What something else decides stays as it is, with the reason.
[[keep]]
path = "src/routes/**"
why = "The router reads the address from the file's name."
```

[Change the rules for a project](docs/change-the-rules.md) shows each part, and [the reference](docs/reference.md#dogtagtoml) lists every key.

## Performance

Dogtag reads its list and settings once, asks Git once for the files, and opens none of them.

[Run the benchmarks](docs/run-the-benchmarks.md) explains how to time dogtag against [ls-lint](https://ls-lint.org) yourself.
`charts.json` holds the measurements of December 30, 2026, of dogtag v0.5.2 and ls-lint v2.3.2.

### Time

<img src="assets/results-time.svg" width="100%" alt="Time of dogtag and ls-lint to check the names of 100,000 files">

<img src="assets/results-time-small.svg" width="100%" alt="Time of dogtag and ls-lint to check the names of 1,000 files">

Each tool checks a tree of TypeScript files 40 times, after rounds that are not counted.
The median for 100,000 files is 117 ms for dogtag and 339 ms for ls-lint, and for 1,000 files 3.6 ms and 5.9 ms.

Both hold the same rules there: the standard's tags, up to three in a name, in their order.
Ls-lint reads them from an `.ls-lint.yml` with one line for each right ending, which `bench/tree` writes from dogtag's list.
Each line holds ls-lint's own `lowercase` rule, one of its cheapest, since ls-lint needs a rule for each ending.

Before the timing starts, both must pass every name in the two trees and refuse all 5,896 wrong ones in a third, and a failed timed run ends the benchmark.
Dogtag gets the names from Git, and ls-lint walks the folders.

Ls-lint is made for a handful of rules, such as kebab-case for each ending, and was not timed with those.

### Memory

<img src="assets/results-memory.svg" width="100%" alt="Peak memory of dogtag and ls-lint checking the names of 100,000 files">

Memory is the peak of the largest process in one run.
For 100,000 files that is Git, which dogtag asks for the names and which holds them all at once: 31.0 MiB against 9.9 MiB for ls-lint.
Dogtag reads them one by one, and itself takes about 12 MiB.

For 1,000 files it is 4.2 MiB for dogtag and 5.2 MiB for ls-lint.
On Linux, it is read with 2 MiB huge pages turned off, since one more or less would move a peak by 2 MiB.

### Size

<img src="assets/results-size.svg" width="100%" alt="Lines of code of dogtag and ls-lint">

The chart counts the Go code of both, without tests, blanks, comments or generated code.
About 940 of dogtag's lines are the command. The others write the website and time the two tools.
[Stave](https://github.com/whaaaley/stave) draws the charts from `charts.json`, and `stave count` counts the lines again.

## Works well with

Dogtag needs none of these other tools.
It checks the names, and a rule tool can check the contents, since the tag in a name picks the files its rules are for.

[Canon](https://github.com/whaaaley/canon), by the author of dogtag, does that for text, code patterns and settings.
In a `canon.toml`, this rule keeps three slow things out of Go files that end in `_hot`:

```toml
[[rule]]
title = "A hot file wastes nothing"
paths = ["**/*_hot.go"]
claims = [
  { op = "not contains", value = "make(" },
  { op = "not contains", value = "defer " },
  { op = "not contains", value = "fmt." },
]
why = """
Code in a hot file runs often, so it makes no new memory and waits for nothing.
"""
```

[Alint](https://github.com/asamarts/alint), [ast-grep](https://ast-grep.github.io) and, for JavaScript and TypeScript, [ESLint](https://eslint.org) pick files by name in their rules too.

## Compared with others

The tools [ls-lint](https://ls-lint.org) and [eslint-plugin-check-file](https://github.com/dukeluo/eslint-plugin-check-file) check file names too, against patterns each project writes itself:

```
                          Dogtag                      ls-lint          eslint-plugin-check-file
What a name must keep to  one standard, and own tags  its rules        its patterns
Without a config          checks each language        needs its rules  needs its patterns
Case, such as kebab-case  not checked                 checked          checked
Folder names              their place and content     checked          checked
```

Choose one of those two to hold how words are written, and dogtag to hold what they mean.
The two work side by side, on the same files and in the same hook.

## Project structure

```
main.go                  entry point
names/                   the check of one name, and standard.json, where every tag comes from
src/
  cli/                   the command, its usage page and its exit codes
  settings/              dogtag.toml
  coverage/              the counts of dogtag cov
docs/
  start.md               a first name, and how to read one
  add-to-a-project.md    the hook, old files and CI
  change-the-rules.md    dogtag.toml
  specification.md       Conventional Files, with its grammar
  reference.md           commands, what is refused, and coverage
  run-the-benchmarks.md  the comparison with ls-lint
site/                    writes the website from the specification and its own page on dogtag
assets/                  the README's header, for a dark and a light page, and the charts above
SKILL.md                 rules for coding agents that name files
AGENTS.md                links to this README, for coding agents
CLAUDE.md                links to this README, for Claude Code
.canon/                  dogtag's rules, checked by canon
.canon-shared/           the canon rules shared word for word with the sibling projects
.hooks/                  the maintainer's Git hooks
.parity/                 which files dogtag keeps in step with its sibling projects
countersign.toml         the checks and hooks only the maintainer may approve changes to
.gitattributes           checks every text file out with LF line endings, on every platform
charts.json              the numbers behind each chart, from which stave draws it
bench/                   the programs scripts/bench times the two tools with
scripts/
  bench                  times dogtag against ls-lint
  check                  runs the lint, test and rule checks
  programs               builds dogtag for each system a release offers
  share.sh               draws the pictures a link to the website shows
.github/workflows/       the checks, the release once they pass, and the website
```

## Testing instructions

Run each check from the repository's root:

```sh
scripts/check lint       # gofmt, go vet per system, exhaustive, own names, and the charts
scripts/check test       # go test ./...
scripts/check cov        # the tests, and how much of the code they reach
scripts/check decisions  # canon's rules in .canon/
scripts/check github     # the page on GitHub, with gh
go run ./site            # writes the website to site/dist
```

`go test -fuzz FuzzCheck -fuzztime 1m ./names` tries names nobody thought of.
When `lint` names a chart, it no longer shows what `charts.json` says or how many lines the files have: `go run github.com/whaaaley/stave@v0.1.2 count` draws it again.

`lint` vets for Linux, macOS and Windows. `test` tries every combination of up to three tags with every separator against a second, plain check written from the grammar.
The website opens from `site/dist` without a server. Its tests need Chrome or Chromium, to see that no label wraps.

[Canon](https://github.com/whaaaley/canon) is a separate tool, and has to be installed.
A GitHub page passes with a description of 115 to 140 characters, a website, at least five topics with `go` among them, and the three badges at the top of the README.

## Releases

Each push to `main` runs `.github/workflows/release.yaml`, which releases dogtag with [cadence](https://github.com/whaaaley/cadence), at the version the workflow pins, once the checks pass, and then adds the programs that `scripts/programs` builds. The website goes online in the same run.

When an upload fails, choose **Re-run failed jobs** on the run's page: it adds what is missing, also after a newer release, which **Re-run all jobs** can't.

## Code style

Dogtag is written in Go with one dependency, `github.com/pelletier/go-toml/v2`, which decodes `dogtag.toml`.
The website is written with one more, `github.com/yuin/goldmark`, which turns the specification into a page. The command doesn't hold it.
`gofmt` formats the code and `go vet` checks it.

## Unsupported

These were left out on purpose:

- **Renaming files.** Dogtag says what the name should be. Changing what imports it is for the language's own tools, such as an editor's rename.
- **Languages whose names have no separator,** such as Java's `NotesRouter`.
- **Checking what is in a file.** That is the work of canon or a linter.

## Common issues

### A word is no tag

```
dogtag: retry.utils.ts: "utils" is not a tag
next: name it retryUtils.ts, or say better what it does
```

**Why:** Behind a dot stands only a tag, and each one promises something about the file.

**Fix:** Name what the file does, such as `retry.ts`, or give the word its promise in `dogtag.toml`:

```toml
version = 1

[[tag]]
name = "utils"
promise = "Small helpers of one subject."
languages = ["typescript"]
```

### A framework decides the name

```
dogtag: src/routes/posts.$id.tsx: "$id" is not a tag
next: take it out of the name, or list the name under [[keep]] in dogtag.toml
```

**Why:** The framework reads the page's address from the file's name, so the name can't change.

**Fix:** Keep the names in that folder, with the reason, in `dogtag.toml`:

```toml
version = 1

[[keep]]
path = "src/routes/**"
why = "The router reads the address from the name."
```

### A folder is used another way

```
dogtag: tools/build.ts: the file lies loose in "tools", which has a folder for each thing
next: move it into a folder of its own there
```

**Why:** The standard gives a few folder names, such as `tools`, a meaning of their own.

**Fix:** Rename the folder, or keep its loose files, with the reason, in `dogtag.toml`:

```toml
version = 1

[[keep]]
path = "tools/*"
why = "Loose scripts, one file each."
```

### The hook doesn't run

**Why:** Git reads which folder holds the hooks from each clone's own settings.

**Fix:** Run this once in the clone:

```sh
chmod +x .hooks/pre-commit
git config core.hooksPath .hooks
```

## License

Dogtag is released under the [MIT license](LICENSE).
