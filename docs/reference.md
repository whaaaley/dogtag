# Reference

[Start here](start.md)

Look things up here. To learn how to do something, see the pages listed in [Start here](start.md#what-next). The tags and folders themselves are in [Conventional Files](specification.md).

- [Commands](#commands)
- [What a name must be](#what-a-name-must-be)
- [Where a folder must be](#where-a-folder-must-be)
- [dogtag.toml](#dogtagtoml)
- [What dogtag cov counts](#what-dogtag-cov-counts)
- [Exit codes](#exit-codes)
- [Common problems](#common-problems)

## Commands

| Command | Checks or prints |
| --- | --- |
| `dogtag` | every file Git tracks in the current folder and below |
| `dogtag --staged` | only staged files that are new, copied or renamed |
| `dogtag <path>...` | these names, whether or not they exist |
| `dogtag cov` | how many names follow the standard |
| `dogtag cov --json` | the same as one line of JSON |
| `dogtag --version` | prints the version |
| `dogtag help` | prints the help page |

A file called `cov` or `help` is checked as `./cov` or `./help`. A file in a language that isn't listed, such as `.md`, always passes.

## What a name must be

| Message | Instead of | Write |
| --- | --- | --- |
| `"hot" comes before "edge"` | `read_edge_hot.go` | `read_hot_edge.go` |
| `"utils" is not a tag` | `retry.utils.ts` | `retryUtils.ts`, or better what it does |
| `"router" and "schema" take the same place` | `notes.router.schema.ts` | two files |
| `"test" stands behind "."` | `records.test.go` | `records_test.go` |

- Where `_` joins tags, it also joins ordinary words. So `read_cache.go` passes.
- Some tags are only for some languages, and ordinary words elsewhere.
- Below `edges`, `clients`, `consumers`, `scheduled` or `workflows`, one free word may follow the name: `src/edges/notes.db.ts`. A service that is itself called `edges` doesn't count.

Dogtag suggests a name only when that name would pass.

## Where a folder must be

A folder may have any name. A few names have a place:

| Message | For example |
| --- | --- |
| `the folder "scripts" stands inside src` | `src/scripts/release.ts` |
| `the folder "core" stands outside src and lib` | `core/runtime.ts` |
| `the file lies loose in "services"` | `services/worker.ts`, instead of `services/worker/` |
| `"docs" holds no code` | `docs/build.ts` |

- Of a file's folders, only the first fault is named.
- Folders are read from the repository's root. Outside a repository, it's the current folder.
- A path is read as written. Dogtag doesn't look where a link leads.
- A folder right inside `services`, `crates`, `cmd`, `packages`, `third_party`, `tools` or `domains` has a name of its own. So `services/docs/config.ts` passes.
- Below a folder that starts with a dot, such as `.github`, none of this counts.

## dogtag.toml

Dogtag reads the nearest one, from the current folder up to the repository's root. Outside a repository, only the current folder counts. [Change the rules for a project](change-the-rules.md) shows each part.

| Key | Holds |
| --- | --- |
| `version` | must be `1` |
| `tag.name`, `tag.promise` | a tag of your own, and what it says; both needed |
| `tag.languages` | `go`, `rust`, `c`, `python`, `ruby`, `typescript`; without it, all |
| `tag.place` | where it stands in a name; without it, `holds` |
| `separators` | an ending, and `.` or `_` |
| `keep.path`, `keep.why` | names that stay, and the reason; both needed |

A `path` starts in the folder where the file is.
The places, in their order: `hot`, `edge`, `holds`, `runs`, `purpose`, `build`, `system`, `processor`, `test`.

Any other key is refused. So is a tag the standard already has, and another separator for Go.

## What dogtag cov counts

Run it in the project's root.

- The share is of files in a listed language. The others stand in `Not counted`.
- A name follows when it and its folders have no fault. A wrong name that `dogtag.toml` keeps doesn't.
- A name carries a tag when a tag of the standard or your own is in it. A free word below `edges` is none.
- Numbers are rounded down, so 100% means every name.
- A folder's row counts the files right in it. The most names to change come first. After ten rows, one line stands for the rest.
- A line whose number is 0 is left out.

With `--json`, every folder that has a name to change is listed:

```json
{"names":4,"follow":2,"tagged":1,"kept":0,"wrong":2,"other":1,"folders":[{"path":"src","names":3,"wrong":2}]}
```

`names` is `follow`, `kept` and `wrong` together. `other` is the files not counted.

## Exit codes

| Exit code | Means |
| --- | --- |
| 0 | every name passes, or what you asked for was printed; `cov` gives 0 at any share |
| 1 | a name or a folder is wrong, each named on stderr |
| 2 | dogtag couldn't check, and says why |

With `cov --json`, a folder name that isn't valid UTF-8 gives 2, since JSON can't hold it.

## Common problems

**macOS won't open a downloaded dogtag.** It blocks a program that isn't signed until you choose **Open Anyway**, once, in System Settings under [Privacy & Security](https://support.apple.com/guide/mac-help/mh40617/mac).

**Windows says it protected your PC.** Choose **Run anyway**, again for each new version. A company's policy [can block that choice](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation).

**The hook doesn't run.** Git reads `core.hooksPath` from each clone's own settings. Run `git config core.hooksPath .hooks` there, and make the hook executable.

**A folder means something else here.** Your `tools` may hold loose files. Rename the folder, or [keep its files](change-the-rules.md#keep-a-name) with `path = "tools/*"`.

**A framework decides the name,** as in `[...slug].ts`. [Keep the folder](change-the-rules.md#keep-a-name).
