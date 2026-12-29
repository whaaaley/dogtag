# Add dogtag to a project

[Start here](start.md)

## Check each new file

Save this as `.hooks/pre-commit`:

```sh
#!/bin/sh
exec go run github.com/whaaaley/dogtag@latest --staged
```

Then let Git use it. Each clone needs this once:

```sh
chmod +x .hooks/pre-commit
git config core.hooksPath .hooks
```

Git now refuses a commit that adds, copies or renames a file to a wrong name. Files you had before aren't checked, so rename them when you like.

## Rename the old files

`dogtag cov` lists the folders with the most work first. Then see what is wrong in one of them, still from the project's root, where `dogtag.toml` is:

```sh
dogtag 2>&1 | grep -A 1 "src/routes/"
```

Rename with your editor, which also changes the imports. Dogtag renames nothing.

A name that a framework decides can [stay as it is](change-the-rules.md#keep-a-name).

## Check everything in CI

Once every name is right:

```sh
go run github.com/whaaaley/dogtag@v0.4.2
```

It exits 1 when a name is wrong. Name a version there, so a new release can't stop your work.
