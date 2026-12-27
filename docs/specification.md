# Conventional Files 1.1.0

## Summary

Conventional Files is a light convention for the names of files and folders. A name says what a file is, so a person or an agent knows it before opening the file, and a tool can check the name.

It is for file names what [Conventional Commits](https://www.conventionalcommits.org) is for commit messages.

A name is built like this:

```
<name>[<separator><tag>]...<ending>
```

Three tags do most of the work:

1. **`hot`** runs often, so it wastes nothing and waits for nothing.
2. **`edge`** reaches outside the program, to a file, a database or another service, and decides nothing.
3. **`test`** tests, and touches nothing outside. With `integration` before it, it uses the real thing.

**A name without a tag means something too:** plain logic that reaches nothing outside the program.

## Examples

| Name | Says |
| --- | --- |
| `retry.go` | Plain logic |
| `read_hot.rs` | Runs often |
| `records_edge.go` | Reaches outside |
| `records_edge_integration_test.go` | A test of it, against the real thing |
| `read_hot_edge_unix.go` | Runs often, reaches outside, and is built for Unix |
| `notes.router.ts` | What a server answers to |
| `notes.router.test.ts` | Its test |
| `src/edges/notes.db.ts` | Reaches a database |
| `dialog.browser.test.ts` | A test that needs a real browser |

## Specification

The words MUST, MUST NOT, SHOULD and MAY are used as [RFC 2119](https://www.ietf.org/rfc/rfc2119.txt) describes them.

1. A name MUST start with a word of its own. Tags MAY follow it, and the language's ending closes it.
2. The parts MUST be joined by the separator that is usual in the language: `_` in Go, Rust, C, Python and Ruby, and `.` in TypeScript, JavaScript and Vue. A project MAY set another one for a language, except for Go, which reads `_test` and `_linux` itself. A tag MUST NOT stand behind the separator of another language, as in `records.test.go`.
3. A tag MUST be a word from the list below, or one that the project has added. It is a word in the name of a file, neither a tag in Git nor a build tag in Go.
4. Tags MUST stand in this order: `hot`, `edge`, what the file holds, what its test runs on, what it is for, how it is built, the system, the processor, and `test` last. A name MUST NOT have two tags of the same place.
5. Tags are read from the end of the name, up to the first word that is not a tag.
6. Where the separator is a dot, a word that is not a tag MUST NOT stand between the name and the ending, except as rule 11 allows. Where it is `_`, which also joins ordinary words, such a word is part of the name.
7. `integration`, `live` and `browser` are tags only in the name of a test or a fixture. Elsewhere they are ordinary words, so `is_live.go` has no tag.
8. A tag means what the list says. In the name of a test or a benchmark, the tags `hot`, `edge` and those for what a file holds say what is tested. A name without a tag means plain logic that reaches nothing outside the program, and a component in `.tsx` and `.vue` files. A script for working on the project, and the file a program starts in, need no tag even if they reach outside. This convention is about names only: making sure that a file's contents match its name is the work of another tool, such as [canon](https://github.com/whaaaley/canon) or a linter.
9. Where a language gives a word in a name its own meaning, the language wins. Go, for example, reads `_test`, `_linux` and `_amd64` itself. So a benchmark there is `read_bench_test.go`, since Go runs one only from a file that ends in `_test.go`. A folder counts in the same way: Cargo runs what lies in `tests` as integration tests and in `benches` as benchmarks, so a file there needs no tag in its name.
10. A name that a language, framework or tool loads by itself MAY stay as it is, such as `main.go`, `lib.rs` or `vite.config.ts`.
11. In the folders `edges`, `clients`, `consumers`, `scheduled` and `workflows`, the folder is the tag. Where a dot joins the parts, one word after the name MAY say there what is outside, as in `notes.db.ts` or `checkout.stripe.ts`.
12. A folder MAY have any name. A name from the list of folders below means what the list says, and MUST stand where the list says, at any depth there: outside every `src` folder, inside a `src` or `lib` folder, or anywhere.
13. A file MUST NOT lie right in `services`, `crates`, `cmd`, `packages`, `third_party`, `tools` or `domains`, which have one folder for each thing. Each of those folders has a name of its own, which is not read as a name from the list, so `services/docs/config.ts` belongs to a service called docs.
14. A file MUST NOT lie in `docs` or `assets`, or anywhere below them, except below a folder there whose name begins with a dot, as in `docs/.vitepress/config.ts`.
15. Rules 12 to 14 hold for files with an ending from the table below, so a text or a picture MAY lie anywhere. The folders are those from the root of the project on. A folder whose name begins with a dot belongs to a tool, and neither it nor a folder below it is read as a name from the list.

### Grammar

The same rules, exact enough to write a program from. `{ }` stands for any number of times, `[ ]` for once or not at all, and `|` for a choice.

```
path   = { folder "/" } name ending
name   = first { sep tag }              where sep is "_"
       | first [ sep free ] { sep tag } where sep is "."
first  = { sep } text
free   = text
```

- `ending` is the longest ending of the table below that leaves at least one character before it. A file without one isn't checked.
- `sep` is the separator of the ending's language, and `text` is one or more characters without a `sep` where it is `.`. Where `sep` is `_`, `text` is any characters.
- `tag` is a word that counts in this language and at this place. `integration`, `live` and `browser` count only when `test` or `fixture` follows them in the same name, right away or later.
- The tags are the longest run at the end of the name that leaves `first` at least one word, so `hot.go` has no tag and `hot_test.go` has one. What stands before them is `first`, and `free` where there is one.
- `free` is allowed only below one of the folders in rule 11, where rules 13 and 15 let its name be read as one from the list. A folder in the wrong place still allows it.
- From left to right, each tag's place comes later in the order of rule 4 than the place of the tag before it.
- The part before the tags does not end in the other separator, `.` or `_`, and a word that would count as a tag there, unless only separators stand before that. So `_test.ts` has a word of its own, and `notes_test.ts` is wrong.

A name that fits is right, and any other name with one of the endings is wrong. The grammar is about the file's own name. Its folders are judged apart, by rules 12 to 15.

| Language | Separator | Endings |
| --- | --- | --- |
| Go | `_` | `.go` |
| Rust | `_` | `.rs` |
| C | `_` | `.c`, `.h` |
| Python | `_` | `.py` |
| Ruby | `_` | `.rb` |
| TypeScript, with JavaScript and Vue | `.` | `.d.ts`, `.d.mts`, `.d.cts`, `.ts`, `.tsx`, `.mts`, `.cts`, `.vue`, `.js`, `.jsx`, `.mjs`, `.cjs` |

### Tags for every language

| Place | Tag | Means |
| --- | --- | --- |
| hot | `hot` | Runs often, so it wastes nothing and waits for nothing |
| edge | `edge` | Reaches outside the program, and decides nothing. In TypeScript it is the folder `edges` |
| runs | `integration` | The test or fixture uses the real thing on this computer: a database, files, a program |
| runs | `live` | The test or fixture uses a service on the internet |
| purpose | `bench` | Measures. Nothing that ships loads it |
| purpose | `demo` | Shows one thing. Nothing that ships loads it |
| purpose | `fixture` | Ready-made things for tests. Only tests and other fixtures load it |
| build | `cgo`, `nocgo` | Built with C code, or without it. Go only |
| system | `unix` | Built for any Unix system. Go, Rust and C |
| system | `linux`, `darwin`, `windows` | Built for Linux, macOS or Windows. Go, Rust and C |
| system | `other` | Built for every system without a file of its own. Go, Rust and C |
| processor | `amd64`, `arm64` | Built for that processor. Go, Rust and C |
| test | `test` | A test. Without `integration`, `live` or `browser` before it, it touches nothing outside |

### Tags for the web

They count in TypeScript, JavaScript and Vue files only.

| Place | Tag | Means |
| --- | --- | --- |
| holds | `page` | One screen with an address |
| holds | `routes` | The list of addresses, and the only place for it |
| holds | `router` | What the server answers to |
| holds | `schema` | The shape of data, checked where it comes in. It asks nothing outside |
| holds | `tables` | The database's tables, and the only place that makes them |
| holds | `operations` | The decisions about one subject. It loads no edge |
| holds | `workflow` | Long work, in steps |
| holds | `entrypoint` | A door that other programs may call |
| runs | `browser` | The test or fixture needs a real browser |
| purpose | `config` | Read by a tool before anything runs |
| test | `spec` | A test of the running app in a browser |

### Folders

| Where | Folder | Means |
| --- | --- | --- |
| anywhere | `src` | What ships, with its tests beside it |
| anywhere | `tests` | Tests of a whole program, and what they need |
| anywhere | `bench` | Programs that measure |
| anywhere | `benches` | Programs that measure, where Cargo looks for them |
| anywhere | `examples` | How to use it |
| anywhere | `docs` | Text to read |
| anywhere | `assets` | Pictures, sounds and fonts |
| outside `src` | `services` | One folder for each program that is deployed by itself |
| outside `src` | `crates` | One folder for each Rust crate |
| outside `src` | `cmd` | One folder for each Go command |
| outside `src` | `lib` | Shared inside the project |
| outside `src` | `packages` | One folder for each package |
| outside `src` | `third_party` | Other people's code, kept apart |
| outside `src` | `tools` | One folder for each program that helps to work on the project |
| outside `src` | `scripts` | Small programs run by hand or in CI |
| inside `src` or `lib` | `domains` | One folder for each part of the product, named by its own word |
| inside `src` or `lib` | `core` | What two or more domains use |
| inside `src` or `lib` | `components` | Shared pieces of the screen |
| inside `src` or `lib` | `edges` | Reaches outside the program, and decides nothing |
| inside `src` or `lib` | `clients` | Edges that ask another service |
| inside `src` or `lib` | `consumers` | Edges that a queue starts |
| inside `src` or `lib` | `scheduled` | Edges that a clock starts |
| inside `src` or `lib` | `workflows` | The steps of long work |

### Tags of your own

A project MAY add tags. Each MUST have a promise, a sentence that says what it means. It stands for what the file holds, unless the project gives it another of the places above. In `dogtag.toml`:

```toml
version = 1

[[tag]]
name = "check"
languages = ["typescript"]
promise = "Looks for one sort of mistake, and changes nothing."
```

A project MUST NOT give a tag from the list another meaning, or change the order.

## Rules to pick from

The names are the standard. Whether a file's contents match its name is a question for another tool. A project picks its own rules for that, and a tool such as canon or a linter can aim them at a tag by the file's name, for example like this:

| Tag | Go | Rust | TypeScript |
| --- | --- | --- | --- |
| `hot` | No `make`, no `append` without room, no `defer`, no `fmt` | No `clone`, `collect`, `format!` or `Box::new` | No object or array literals, no `new`, no `await` |
| `edge` | `os`, `net`, `os/exec` and `time.Now` only here | `std::fs`, `std::net` and `std::process` only here | The database, `fetch` and `Date.now` only in `edges` |
| `test` | No `os/exec`, `net` or `t.TempDir` | No `std::fs` or `std::process` | No `node:fs`, and a run without a database |
| `fixture` | Only tests and other fixtures load it | the same | the same |
| `operations` | | | No import from `edges` |
| `schema` | | | No import from `edges`, and no clock |

## Why use it

- **An agent sees the name before the code.** It knows which files to leave alone and which rules hold in a file, without reading it.
- **A rule can aim.** "No allocations" is too strict for a whole project, and right for `*_hot.go`.
- **Fast tests run alone,** since the name says which ones need nothing.
- **What reaches outside is easy to find,** for a review or a test.

## Questions

**Does this rename everything?** No. A name without a tag is right as it is, as long as the file reaches nothing outside. Start with one tag, such as `hot` or `integration`.

**What if a file fits two tags?** Name both in their order, as in `read_hot_edge.go`. If two of them share a place, split the file.

**Can a check find a wrong name?** It finds a wrong order, and in TypeScript a word that isn't a tag. It doesn't look into the file. Whether the contents match the name takes a tool that reads them, such as canon or a linter, and sometimes a reviewer: no program can say whether an edge decides something.

**Why isn't `utils` a tag?** It says nothing about the file. `retry.ts` says more than `retry.utils.ts`.

**What about Java, Swift and other languages with names like `NotesRouter`?** They have no separator between the words. This version leaves them out.

**Must I use a tool?** No. `dogtag` checks names against this list, in a commit hook or in CI, and the convention works without it.

## Where it comes from

Inspired by Lauren Tan (poteto), who spoke on Syntax about putting context into file names, where an agent sees it without opening the file and a lint rule can aim at it: [Poteto's secret to quality AI Code, from 12:20](https://www.youtube.com/watch?v=oUxt3qG3QvE&t=740s), with a [transcript, from the same part](https://syntax.fm/show/1064/stop-writing-markdown-for-your-ai/transcript#t-740). The form follows [Conventional Commits](https://www.conventionalcommits.org) and [Conventional Branch](https://conventionalbranch.org). None of them had a part in this text or stands behind it.
