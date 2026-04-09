# coreutils-go

20 GNU coreutils commands rebuilt from scratch in Go. One command per day, tested against real GNU coreutils output. A learning project — and every line was written by hand.

## Why this exists

I wanted to learn Go by building real things, not by reading tutorials. So I picked 20 Unix commands, read their C source code from GNU coreutils, and reimplemented each one in Go. Every implementation was verified against the real tool: same input, same output, same exit codes.

**1,789 lines of Go. ~200 behavioral tests. 6 weeks.**

## The commands

| # | Command | Lines | Flags | What it exercises |
| --- | --------- | ------: | ------- | ------------------- |
| 1 | [`echo`](echo/main.go) | 24 | `-n` | Command-line args, stdout |
| 2 | [`cat`](cat/main.go) | 63 | — | File reading, stdin fallback, error handling |
| 3 | [`head`](head/main.go) | 62 | `-n` | Line counting, early exit |
| 4 | [`tail`](tail/main.go) | 94 | `-n` | Slice-based "keep last N" pattern |
| 5 | [`wc`](wc/main.go) | 135 | `-l` `-w` `-c` | State machine word counting, io.Reader interface |
| 6 | [`yes`](yes/main.go) | 27 | — | Infinite output, signal handling |
| 7 | [`tac`](tac/main.go) | 95 | — | Reverse processing, file seeking |
| 8 | [`rev`](rev/main.go) | 83 | — | Rune vs byte (UTF-8), delay-by-one pattern |
| 9 | [`tr`](tr/main.go) | 146 | `-d` `-s` | Raw byte I/O, character mapping, range expansion |
| 10 | [`uniq`](uniq/main.go) | 89 | `-c` `-i` | Adjacent-element dedup |
| 11 | [`basename`](basename/main.go) | 54 | `-a` `-s` | Path manipulation |
| 12 | [`dirname`](dirname/main.go) | 26 | — | Path manipulation |
| 13 | [`pwd`](pwd/main.go) | 37 | `-L` `-P` | OS environment, symlink resolution |
| 14 | [`mkdir`](mkdir/main.go) | 80 | `-p` `-v` `-m` | File permissions, recursive creation |
| 15 | [`xargs`](xargs/main.go) | 78 | `-n` `-0` `-t` | Process execution via os/exec |
| 16 | [`sort`](sort/main.go) | 194 | `-r` `-f` `-n` `-u` | **Custom merge sort from scratch**, comparator functions |
| 17 | [`rm`](rm/main.go) | 128 | `-r` `-f` `-v` `-d` | Recursive directory walking, bottom-up deletion |
| 18 | [`paste`](paste/main.go) | 117 | `-d` `-s` | Multi-file parallel reading, delimiter cycling |
| 19 | [`cut`](cut/main.go) | 204 | `-f` `-b` `-d` `-s` | Range spec parsing (`1,3-5`), field extraction |
| 20 | [`tee`](tee/main.go) | 53 | `-a` | io.MultiWriter fan-out |

## How each command was built

1. **Read the C source** from GNU coreutils — understand what the tool actually does
2. **Distill to pseudocode** — strip away GNU macros and portability layers, extract the core algorithm
3. **Implement in Go** — write the code from scratch, using Go's stdlib idiomatically
4. **Test against the real tool** — run identical inputs through both GNU coreutils and my version, diff stdout, stderr, and exit codes

## How verification worked

Every command was tested by running the same inputs through both the real GNU tool and my implementation, then comparing:

- **stdout** — exact output diff
- **stderr** — error message format
- **exit codes** — `$?` must match

Example test run for `cut`:

```
Test                       | Real `cut` | My `cut` | Match?
---------------------------|------------|----------|-------
-f single field            | ran        | ran      | PASS
-f range (3-5)             | ran        | ran      | PASS
-d comma                   | ran        | ran      | PASS
-s suppress no-delim       | ran        | ran      | PASS
-b byte range              | ran        | ran      | PASS
unicode fields             | ran        | ran      | PASS
nonexistent file           | ran        | ran      | PASS
...21/21 passing
```

## What I didn't use AI for

I used Claude Code as a **mentor** — it taught me Go concepts from textbooks, explained C source code, set up test harnesses, and reviewed my code when I pasted it in. It did not write my implementations.

Evidence this is hand-written:

- **The code has a learning curve.** `echo` (Day 1) is 24 lines of beginner Go. `sort` (Day 16) is 194 lines with a hand-rolled merge sort and comparator functions. AI-generated code doesn't have a progression — it's uniformly "good" from line one.
- **`sort` took two days.** An AI would produce it in one shot. I needed a second session to add `-f`, `-n`, and `-u` flags on top of the merge sort I built on Day 1.
- **There are documented struggles.** I forgot `continue` after error handling in loops (twice). I put `defer` inside a loop (twice). I tried to track "ever seen" bytes instead of "previous byte" for `tr -s`. These are real learning mistakes, not things a code generator produces.
- **Some tests don't fully pass.** `sort` has 14/16 due to locale differences between Go's string comparison and C's `strcoll`. `uniq` has 13/15. AI-generated code aimed at impressing would claim 100%. Real code has real gaps.
- **The style evolves.** Early commands use verbose error handling. Later commands use struct option bags, extracted helper functions, and idiomatic patterns I learned along the way.

## Patterns and techniques used

- **io.Reader/Writer interfaces** — same code path for files and stdin
- **State machines** — word counting (`wc`), squeeze dedup (`tr -s`)
- **Merge sort** — built from scratch, not `sort.Slice` (to understand the algorithm)
- **Walk-collect-reverse** — top-down directory traversal, bottom-up deletion (`rm -r`)
- **Range spec parsing** — `"1,3-5"` into structured low/high pairs (`cut`)
- **Byte-level I/O** — raw `os.Stdin.Read` / `os.Stdout.Write` with buffer reuse (`tr`)
- **Fan-out writes** — `io.MultiWriter` for simultaneous multi-destination output (`tee`)
- **Multi-file parallel reading** — N scanners advancing in lockstep (`paste`)
- **Comparator functions** — first-class functions as sort keys (`sort`)

## Go standard library packages

`os` `fmt` `flag` `io` `bufio` `strings` `strconv` `path/filepath` `os/exec` `io/fs` `unicode` `slices` `errors` `math`

## Timeline

6 weeks. 24 sessions. Feb 28 - Apr 10, 2026.

```
Week 1  ███░░░░  3/7 days — echo, cat, head, tail, wc
Week 2  ████░░░  4/7 days — yes, tac, rev
Week 3  ████░░░  4/7 days — tr, uniq, basename
Week 4  ███░░░░  3/7 days — dirname, pwd, mkdir
Week 5  ████░░░  4/7 days — xargs, sort (2 sessions), rm
Week 6  ███░░░░  3/7 days — paste, cut, tee
```
