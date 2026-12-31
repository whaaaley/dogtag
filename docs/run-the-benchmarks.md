# Run the benchmarks

[Start here](start.md)

## Compare with ls-lint

```sh
scripts/bench
```

This times the newest release against [ls-lint](https://ls-lint.org), on 1,000 and on 100,000 files. It writes the numbers to `charts.json`, and has [stave](https://github.com/whaaaley/stave) draw its three charts from them.

It installs ls-lint with Go. You need [hyperfine](https://github.com/sharkdp/hyperfine) and GNU time, which macOS names `gtime`.

It won't start while the computer is busy, with a load above 1.5. Set `BENCH_ANY_LOAD=1` to run it anyway.

## What it measures

- Both hold the same rules: the standard's tags, up to three in a name, in their order.
- Both must first pass every name in the two trees, and refuse all 5,896 wrong ones in a third.
- Each then checks a tree 40 times. The first rounds don't count, and a failed run ends the benchmark.

How the two differ:

- Dogtag gets the names from Git. Ls-lint walks the folders.
- Ls-lint reads its rules from an `.ls-lint.yml` with a line for each right ending. It is made for a handful of rules, and wasn't timed with those.
