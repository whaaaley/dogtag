---
name: dogtag
description: "Names files by Conventional Files, so a name says what the file is and promises, and checks them by hand or in a git pre-commit hook. Use when creating, renaming or splitting a file, when dogtag or a pre-commit hook refuses a name, or when editing dogtag.toml."
---

Name a file `<name>[<separator><tag>]...<ending>`, such as `read_hot_edge.go` or `notes.router.test.ts`
The separator is `_` in Go, Rust, C, Python and Ruby, and `.` in TypeScript, JavaScript and Vue

Take tags only from [the specification](docs/specification.md) and the project's `dogtag.toml`, in the specification's order
Read the nearest `dogtag.toml` first, from your folder up to the root, since it may add tags, change a separator or keep names as they are

Give a tag only when the file keeps its promise: `hot` wastes nothing, `edge` reaches outside and decides nothing, and `test` alone touches nothing outside
A test that uses files, a database or a program is `integration` before `test`
A name without a tag promises plain logic that reaches nothing outside

Put a file only where [the list of folders](docs/specification.md#folders) lets it lie: no loose file in `services`, `cmd`, `tools` or `domains`, no code in `docs` or `assets`, and `edges` or `core` only inside `src` or `lib`

Never use `utils`, `helpers` or `misc`: say what the file does

Read a name before opening the file, and hold the tag's promise when you change what is in it

Follow the `next:` line when dogtag refuses a name, and change every import with it
Read exit 1 as names to change, and exit 2 as a bad argument, `dogtag.toml` or a missing Git repository

Run `dogtag cov` at the project's root to see how many names follow and which folders to change first

Add a tag to `dogtag.toml` only when several files share a promise that a check can hold, and write that promise there
