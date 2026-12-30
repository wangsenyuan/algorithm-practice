# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

A Go competitive programming practice repository solving problems from Codeforces, AtCoder, CodeJam, CodeWars, Luogu, Nowcoder, and Gym contests. Solutions use only the Go standard library. A couple of older tests import `github.com/stretchr/testify`; new tests should not add dependencies. LeetCode and CodeChef solutions live in separate repositories.

## Commands

```bash
# Run all tests in a specific problem's package
go test ./src/codeforces/set1/set18/set185/set1857/g/

# Run a single test case
go test ./src/codeforces/set1/set18/set185/set1857/g/ -run TestSample1

# Run all tests (slow — tens of thousands of packages) must ask permission before execution
go test ./...

# Update Go version (keep GO_VERSION in .github/workflows/go.yml in sync)
go mod edit -go 1.27.0
go mod tidy

# Regenerate docs/index, then copy the new counts into README.md
go run ./tools/indexgen

# Test the maintenance tools
go test ./tools/indexgen
python3 -m unittest discover -s tools/timeline
```

## Code Structure

Each problem lives in its own directory as `package main`:

- `solution.go` — `main()` reads from stdin/writes to stdout; `solve(...)` contains the algorithm
- `solution_test.go` — calls `drive(...)` with raw sample input and expected outputs
- `problem.md` — optional local statement and explanation
- `solution.kt`, `solution.cpp` — optional translations in other languages

### Directory Conventions

- **Codeforces**: `src/codeforces/set{X}/set{XY}/set{XYZ}/set{XYZW}/{letter}/` where `XYZW` is the contest number
  - `1857G` → `src/codeforces/set1/set18/set185/set1857/g/`
  - Contests below 1000 pad to three digits: `868B` → `src/codeforces/set0/set8/set860/set868/b/`, `41B` → `src/codeforces/set0/set0/set040/set041/b/`
- **AtCoder ABC**: `src/atcoders/abc/abc{N00}/abc{NX0}/abc{NXY}/{letter}/`, e.g. `src/atcoders/abc/abc200/abc240/abc248/e/`
- **AtCoder ARC**: `src/atcoders/arc/arc{N00}/arc{NXY}/{letter}/`, e.g. `src/atcoders/arc/arc100/arc127/d/`
- **AtCoder AGC**: `src/atcoders/agc/agc{NNN}/{letter}/`
- **Luogu**: `src/luogu/set{N}/p{id}/`, where `N` is the problem id divided by 1000, e.g. `src/luogu/set10/p10031/`
- **Gym**: `src/gym/set{contest_id}/{letter}/`
- **Nowcoder**: `src/nowcoder/contest/p{contest_id}/{letter}/`

Some older directories use a different grouping. Leave existing paths as they are, because `docs/timeline` links to them.

### Solution Template Pattern

Every `solution.go` embeds its own I/O helpers (no shared utility package). The preferred pattern separates I/O into a `drive()` function.

**Requirement: `drive` executes one test case only.** For multi-test input, `main` reads `t` and calls `drive` once per case. Do **not** put the `t`-loop inside `drive`.

```go
package main

import ("bufio"; "fmt"; "os")

func main() {
    reader := bufio.NewReader(os.Stdin)
    writer := bufio.NewWriter(os.Stdout)
    defer writer.Flush()

    var tc int
    fmt.Fscan(reader, &tc)
    for range tc {
        fmt.Fprintln(writer, drive(reader))
    }
}

func drive(reader *bufio.Reader) <type> {
    // parse ONE test case using fmt.Fscan or custom readX helpers
    return solve(...)
}

// I/O helpers (when fmt.Fscan is insufficient): readNum, readTwoNums, readNNums, readInt, readInt64, etc.
// Math helpers (when needed): mul, add, pow (modular arithmetic, typically mod=998244353 or 1e9+7)
// Data structures (when needed): UFSet (union-find), segment trees, etc.

func solve(...) <type> {
    // algorithm
}
```

If the problem has a single test (no leading `t`), `main` may call `drive` once without a loop.

### Test Pattern

Tests pass raw input strings to `drive()` — the same I/O path used in production.

**Requirement: one case, one sample.** Each `TestSampleN` covers exactly one test case from the official sample (or a custom case). Do **not** pack the whole multi-test sample into a single `TestSample`. The input string is the body of one case only — no leading `t`.

```go
package main

import (
    "bufio"
    "strings"
    "testing"
)

func runSample(t *testing.T, s string, expect <type>) {
    t.Helper()
    reader := bufio.NewReader(strings.NewReader(s))
    res := drive(reader)
    if res != expect { // or !reflect.DeepEqual for slices/structs
        t.Fatalf("Sample expect %v, but got %v", expect, res)
    }
}

func TestSample1(t *testing.T) {
    runSample(t, `3
1 2 3
1 2 3
`, "YES")
}

func TestSample2(t *testing.T) {
    runSample(t, `1
9
8
`, "NO")
}
```

### Notes

- Each `solution.go` is self-contained — copy I/O helpers into every new file rather than importing a shared package.
- Problem statements are sometimes stored as `problem.md` or `readme.md` alongside the solution.
- Some solutions include Chinese comments explaining the algorithm approach.
- When adding a new problem, follow the two requirements above (`drive` = one case; tests = one case per `TestSample`).
- If a new package is only a scaffold, leave `solve` as a `TODO`. Once `solve` is implemented, remove the scaffold `## Status` note from `problem.md`.
- Interactive problems use unbuffered `fmt` I/O on `os.Stdin` and `os.Stdout`.

## Maintenance

- `docs/index/` is generated by `tools/indexgen`. Do not edit it by hand.
- `docs/timeline/` is append-only. Update it only when asked, following `.agents/skills/build-learning-timeline/SKILL.md`.
- CI in `.github/workflows/go.yml` tests only the Go packages changed by a push or pull request.
