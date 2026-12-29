# Start here

Dogtag checks that file names say what a file is. It keeps to [Conventional Files](specification.md).

## 1. Check a name

```sh
dogtag read_edge_hot.go
```

```
dogtag: read_edge_hot.go: "hot" comes before "edge"
next: name it read_hot_edge.go
```

A good name prints nothing:

```sh
dogtag read_hot_edge.go
```

The file doesn't have to exist. Dogtag reads the name, and never what is inside.

## 2. Read a name

| Part | Here | Says |
| --- | --- | --- |
| name | `read` | what it's about, in a word of your own |
| tag | `hot` | that it runs often |
| tag | `edge` | that it reaches outside the program |
| ending | `.go` | the language |

A name may have no tag, or several. [The tags](specification.md) always stand in the same order, and some are only for some languages. TypeScript, JavaScript and Vue join them with a dot: `read.hot.ts`.

## 3. Check your project

In the root of a Git repository:

```sh
dogtag
```

It names each file to change, and what to do. To see how far along you are:

```sh
dogtag cov
```

```
50% of 4 names follow the standard (2 of 4)
50% of those carry a tag (1 of 2), and a name can't tell whether the others need one
Not counted: 1 file whose ending no listed language has

2 names to change, by folder:
  2 of 3  src
```

## What next

| I want to | Read |
| --- | --- |
| check each new file, and leave the old ones | [Add dogtag to a project](add-to-a-project.md) |
| add a tag, or keep a name that breaks a rule | [Change the rules for a project](change-the-rules.md) |
| see every tag and folder | [Conventional Files](specification.md) |
| look something up | [Reference](reference.md) |
| time dogtag | [Run the benchmarks](run-the-benchmarks.md) |
