# Change the rules for a project

[Start here](start.md)

Put `dogtag.toml` in your repository's root. It counts in every folder below, up to one with a `dogtag.toml` of its own. It always starts with its version.

## Add a tag of your own

```toml
version = 1

[[tag]]
name = "check"
promise = "Looks for one sort of mistake, and changes nothing."
languages = ["typescript"]
```

`names.check.ts` now passes. The promise says what a reader may count on.

`typescript` covers JavaScript and Vue too. Without `languages`, the tag is for every language.

## Keep a name

Some names aren't yours to choose. Say which, and why:

```toml
version = 1

[[keep]]
path = "src/routes/**"
why = "The router reads the address from the file's name."
```

The path starts in the folder of `dogtag.toml`. `*` stands for any characters but `/`, and `**` for any at all. So `tools/*` keeps the files right in `tools`, and `tools/**` all below it.

This also keeps the folders of such a file. `dogtag cov` still counts a wrong name as not following, and says how many you keep.

## Join tags with another sign

```toml
version = 1

[separators]
".rs" = "."
```

Rust files are now named like `read.hot.rs`. It is `.` or `_`. Go always keeps `_`, since Go itself reads `_test.go`.
