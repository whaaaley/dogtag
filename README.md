<h1 align="center"><picture><source media="(prefers-color-scheme: light)" srcset="assets/dogtag-header-light.svg"><img src="assets/dogtag-header.svg" alt="dogtag (n.): a small metal tag worn around the neck that says who the wearer is."></picture></h1>

<p align="center">
  <a href="https://github.com/whaaaley/dogtag/actions/workflows/release.yaml"><img src="https://github.com/whaaaley/dogtag/actions/workflows/release.yaml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/whaaaley/dogtag"><img src="https://pkg.go.dev/badge/github.com/whaaaley/dogtag.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="License: MIT"></a>
</p>

**Conventional Files: file names that say what a file is, checked before they land.**

Conventional Files is for file names what [Conventional Commits](https://www.conventionalcommits.org/) is for commit messages.
A name such as `read_hot.go` or `notes.router.test.ts` says what the file is and what it promises, before anyone opens it.

Dogtag is a simple file tree validator for it.
It refuses a name or folder that breaks the [specification](docs/specification.md), and says what to do.
It reads names, never what is in a file: to hold the contents to what the name says, use [canon](https://github.com/whaaaley/canon) with it.

## Quick start

### Install

With [Go](https://go.dev/dl/) 1.27.4 or later, run:

```sh
go install github.com/whaaaley/dogtag@latest
dogtag --version
```

If the second line says `command not found`, add Go's bin folder, usually `~/go/bin`, to your `PATH`.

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

To check each new file as it is committed, write this as `.hooks/pre-commit`, with the version you want, and make it executable:

```sh
#!/bin/sh
exec go run github.com/whaaaley/dogtag@latest --staged
```

Then run `git config core.hooksPath .hooks` in each clone.
Only added, copied and renamed files are checked there, so a project can start today and rename its older files when it likes.

## Background

A coding agent sees a file's name long before its code, and often instead of it.
A name that says "this runs often" or "this reaches outside the program" tells it which rules hold there, and lets a linter aim at just those files.
That works only while every name keeps to one list, so dogtag refuses the ones that don't at the moment they are added.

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
        root, where dogtag.toml is.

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
```

## What it does

A name is a word of its own, then its tags, then the language's ending:

| | Go, Rust, C, Python, Ruby | TypeScript, JavaScript, Vue |
| --- | --- | --- |
| Runs often | `match_hot.go` | `match.hot.ts` |
| A test | `match_test.go` | `match.test.ts` |
| A test against the real thing | `match_integration_test.go` | `match.integration.test.ts` |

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
- **A loose file where each thing has a folder.** `services/worker.ts` belongs into a folder of its own, such as `services/worker/worker.ts`.
- **Code among texts and pictures.** `docs/build.ts` and `assets/draw.ts`, but not `docs/.vitepress/config.ts`, since a folder that begins with a dot belongs to a tool.

```sh
dogtag docs/read_edge_hot.go
# dogtag: docs/read_edge_hot.go: "hot" comes before "edge"
# next: name it read_hot_edge.go
# dogtag: docs/read_edge_hot.go: "docs" holds no code
# next: move the file out of it, or list it under [[keep]] in dogtag.toml
```

- A file with a wrong name in a wrong folder gets both lines. Of its folders, dogtag names the first fault from the root on.
- Folders are read from the repository's root, also when dogtag runs in a folder below it. Outside a repository they are read from the current folder, and a path that leads above that start has no folders to judge.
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

- It looks at every file Git tracks in the current folder and below, so run it at the project's root.
- The percent is of the files whose ending a listed language has. The others, such as a `.md` file, are only named as a number.
- **A name follows** when dogtag finds no fault in it or in the folders above it. A name that `dogtag.toml` keeps despite its fault doesn't, so keeping one never raises the share.
- **It carries a tag** when one of the standard's or the project's own tags stands in the file's own name. A free word below `edges` is no tag.
- Whether a file needs a tag depends on what is in it, which dogtag never reads.
- Percents are rounded down, so 100% means every name.
- A folder's row counts only the files right in it. Folders with the most names to change come first, then the smaller folder, then by path. After ten rows, one line such as `  and 9 more in 5 other folders` stands for the rest.
- The line on kept names, the one on files not counted and the list are left out when their number is 0. The line on tags is left out when no name follows, and ends after its counts when every name that follows carries one.
- When no name counts, the first line is `No file here has an ending a listed language has`.

It exits 0 whatever the share is. To see what is wrong with each name to change, run `dogtag`.

`dogtag cov --json` prints one line, with every folder that has a name to change:

```json
{"names":412,"follow":359,"tagged":112,"kept":4,"wrong":49,"other":96,"folders":[{"path":"src/routes","names":60,"wrong":31},{"path":"src/edges","names":30,"wrong":12},{"path":"src","names":41,"wrong":6}]}
```

`names` is `follow`, `kept` and `wrong` together, and `other` counts the files whose ending no listed language has.
JSON can't hold a folder name that is not valid UTF-8, so dogtag refuses one there and exits 2.

### dogtag.toml

Dogtag reads `dogtag.toml` from the current folder, which in a hook is the repository's root.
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

- `languages` are `go`, `rust`, `c`, `python`, `ruby` and `typescript`, which also covers JavaScript and Vue. Without it the tag is for every language.
- `place` is one of `hot`, `edge`, `holds`, `runs`, `purpose`, `build`, `system`, `processor` and `test`, in that order in a name. Without it the tag says what the file `holds`.
- `[separators]` can't change Go's `_`, since Go itself reads `_test.go`.
- In a `path`, `*` stands for any characters but `/`, and `**` for any characters at all. It is matched against the whole path from the current folder.

Dogtag refuses a file with another version, an unknown key, another separator for Go, a tag without a promise or with a name the standard already has, or a `keep` without its `why`, and exits 2.

## Performance

Dogtag reads its list and settings once, asks Git once for the files, and opens none of them.

`scripts/bench` times dogtag's newest tag against [ls-lint](https://ls-lint.org):

```sh
scripts/bench
```

It installs ls-lint with Go, and needs [hyperfine](https://github.com/sharkdp/hyperfine) and GNU time, which macOS names `gtime`.
It refuses to start while the one-minute load is above 1.5, unless `BENCH_ANY_LOAD=1` is set.
`results.json` and `results-small.json` hold the measurements, with the load, the number of files and wrong names, and both versions: dogtag v0.1.5 and ls-lint v2.3.2.

### Time

<img src="results-time.svg" width="100%" alt="Time of dogtag and ls-lint to check the names of 100,000 files">

<img src="results-time-small.svg" width="100%" alt="Time of dogtag and ls-lint to check the names of 1,000 files">

Each tool checks a tree of TypeScript files 40 times, after rounds that are not counted.
The median for 100,000 files is 97 ms for dogtag and 352 ms for ls-lint, and for 1,000 files 4.2 ms and 5.7 ms.

Both hold the same rules there: the tags of the standard, up to three in a name, in their order.
Ls-lint reads them from an `.ls-lint.yml` with one line for each right ending, which `bench/tree` writes from dogtag's list.
Each of those lines holds ls-lint's own `lowercase` rule, one of its cheapest, since ls-lint needs a rule for each ending.
Before the timing starts, both must pass every name in the two trees and refuse all 5,896 wrong ones in a third, and a timed run that fails ends the benchmark.
Dogtag gets the names from Git, and ls-lint walks the folders.
Ls-lint is made for a handful of rules, such as kebab-case for each ending, and was not timed with those.

### Memory

<img src="results-memory.svg" width="100%" alt="Peak memory of dogtag and ls-lint checking the names of 100,000 files">

Memory is the peak of the largest process in one run.
For 100,000 files dogtag uses more, 33.9 MiB against 12.2 MiB, since it holds Git's whole list at once.
For 1,000 files both use about the same, 7.2 MiB and 7.4 MiB.

### Size

<img src="results-size.svg" width="100%" alt="Lines of code of dogtag and ls-lint">

The chart counts the Go code of both, with tests but without blanks, comments or generated code.
`scripts/loc.sh` draws it again from the tracked files.

## Works well with

Dogtag needs none of these other tools.
It checks the names, and a rule tool can check the contents, since the tag in a name picks the files its rules are for.
[Canon](https://github.com/whaaaley/canon), by the author of dogtag, does that for text, code patterns and settings.
In a `canon.toml`, this rule keeps three slow things out of the Go files whose names end in `_hot`:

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

## Compared with other tools

The tools [ls-lint](https://ls-lint.org) and [eslint-plugin-check-file](https://github.com/dukeluo/eslint-plugin-check-file) check file names too, against patterns each project writes itself:

| | Dogtag | ls-lint | eslint-plugin-check-file |
| --- | --- | --- | --- |
| What a name must keep to | one standard, with a project's own tags added | the rules in `.ls-lint.yml` | the patterns in ESLint's config |
| Without a config | checks every listed language | needs its rules | needs its patterns |
| How the words are written, such as kebab-case | not checked | checked | checked |
| Folder names | where a listed one stands, and what lies in it | checked | checked |

Choose one of those two to hold how words are written, and dogtag to hold what they mean.
They work side by side.

## Project structure

```
main.go                       entry point
names/                        the check of one name, which other programs can import
  standard.json               the list of tags, places, languages and folders, the one file it all comes from
src/
  cli/                        the command, its usage page and its exit codes
  settings/                   dogtag.toml
  coverage/                   the counts of dogtag cov
docs/
  specification.md            Conventional Files, with its grammar
site/                         writes the website from the specification and its own page on dogtag
assets/                       README header graphic, for a dark and a light page
SKILL.md                      rules for coding agents that name files
AGENTS.md, CLAUDE.md          links to this README, for coding agents
.canon/                       dogtag's rules, checked by canon
.canon-shared/                the canon rules shared word for word with the sibling projects
.hooks/                       the maintainer's Git hooks
.parity/                      which files dogtag keeps in step with its sibling projects
countersign.toml              the checks and hooks only the maintainer may approve changes to
.gitattributes                checks every text file out with LF line endings, on every platform
results.json                  benchmark measurements for 100,000 files
results-small.json            the same for 1,000 files
results-*.svg                 the charts above
bench/                        the programs scripts/bench times the two tools with
scripts/
  bench                       times dogtag against ls-lint
  check                       runs the lint, test and rule checks
  loc.sh                      draws results-size.svg
  share.sh                    draws the pictures a link to the website shows
.github/workflows/            check.yaml runs the checks, release.yaml releases main once they pass, and site.yaml publishes the website
```

## Testing instructions

Run each check from the repository's root:

- `scripts/check lint` checks formatting with `gofmt`, runs `go vet ./...` for Linux, macOS and Windows, checks its own file names, and fails when `results-size.svg` shows a different line count from the tracked files.
- `scripts/check test` runs `go test ./...`. It tries every combination of up to three tags with every separator against a second, plain check written from the grammar.
- `scripts/check cov` runs the tests and prints how much of the code they reach.
- `scripts/check decisions` runs [canon](https://github.com/whaaaley/canon) on the rules in `.canon/`.
- `scripts/check github` checks the GitHub page with `gh`: a description of 115 to 140 characters, a website, at least five topics including `go`, and the README's badge block.

`go test -fuzz FuzzCheck -fuzztime 1m ./names` tries names nobody thought of.

`go run ./site` writes the website to `site/dist`, which also opens from there without a server. Its tests need Chrome or Chromium, to see that no label wraps.

## Releases

Each push to `main` runs `.github/workflows/release.yaml`, which releases dogtag with [cadence](https://github.com/whaaaley/cadence), at the version the workflow pins, once the checks pass.

## Code style

Dogtag is written in Go with one dependency, `github.com/pelletier/go-toml/v2`, which decodes `dogtag.toml`.
The website is written with one more, `github.com/yuin/goldmark`, which turns the specification into a page. The command doesn't hold it.
The code is formatted by `gofmt` and checked by `go vet`.

## Unsupported

These were left out on purpose:

- **Renaming files.** Dogtag says what the name should be. The imports that point at the file are for the language's own tools.
- **Languages whose names have no separator,** such as Java's `NotesRouter`.
- **Checking what is in a file.** That is the work of canon or a linter.

## Common issues

**`"utils" is not a tag`.** It promises nothing about the file. Name what it does, such as `retry.ts`, or add a tag with its promise to `dogtag.toml`.

**A folder means something else here,** as `tools` with loose files in it. Rename the folder, or list its files as a `[[keep]]` in `dogtag.toml`, with the reason: `path = "tools/*"` for the loose ones, or `path = "tools/**"` for all below it. Dogtag then refuses neither the name nor the folders of such a file, and `dogtag cov` still counts it as kept when one of them is wrong.

**A framework decides the name,** as in `[...slug].ts` or `posts.$id.tsx`. List the folder as a `[[keep]]` in `dogtag.toml`, with the reason.

**The hook does not run.** Git reads `core.hooksPath` from each clone's own config, so run `git config core.hooksPath .hooks` there, and check that the hook is executable.

## License

Dogtag is released under the [MIT license](LICENSE).
