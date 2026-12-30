# Algorithm Practice In Go

[![Go CI/CD](https://github.com/wangsenyuan/algorithm-practice/actions/workflows/go.yml/badge.svg)](https://github.com/wangsenyuan/algorithm-practice/actions/workflows/go.yml)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

Competitive-programming solutions in Go, organized as self-contained packages by online judge and contest. The repository is mostly standard-library Go: each problem directory owns its parser, `solve` function, tests, and, when available, a local statement or explanation file.

LeetCode and CodeChef solutions were moved out to [lc-fun](https://github.com/wangsenyuan/lc-fun) and [codechef-fun](https://github.com/wangsenyuan/codechef-fun).

## Repository Stats

Generated with `go run ./tools/indexgen`.

| Area | Count |
| --- | ---: |
| Total solutions | 5525 |
| Local problem docs and explanations | 3578 |
| Codeforces solutions | 5050 |
| AtCoder solutions | 317 |

## Browse

- [All generated indexes](docs/index/README.md)
- [Codeforces](docs/index/codeforces.md)
- [AtCoder](docs/index/atcoder.md)
- [Learning timeline](docs/timeline/README.md)
- [Algorithm index](docs/algorithms.md)

The generated indexes are path-oriented on purpose. Many older packages do not have normalized titles or topic tags, but the package paths are stable and link directly to local `problem.md`, `readme.md`, or `README.md` files when those docs exist. The learning timeline records short notes on newly added solutions by date.

## Layout

```text
src/
  codeforces/set1/set18/set185/set1857/g/
    problem.md
    solution.go
    solution_test.go
  atcoders/abc/abc200/abc240/abc248/e/
    problem.md
    solution.go
    solution_test.go
  atcoders/arc/arc100/arc127/d/
    readme.md
    solution.go
    solution_test.go
  luogu/set1/p1007/
  gym/set104337/b/
  codejam/
  codewars/
  nowcoder/
  geeks/
  learn/
docs/
  index/       generated solution indexes
  timeline/    dated learning notes
  superpowers/ design notes and plans for earlier changes
tools/
  indexgen/    regenerates docs/index
  timeline/    finds packages missing from the learning timeline
```

Most packages use `package main`. `solution.go` contains the production stdin/stdout path and the algorithm; `solution_test.go` calls the same parsing path or `solve` function with sample data. A few packages also include a translation such as `solution.kt` or `solution.cpp`.

## Run Tests

The module uses Go 1.27. Run one problem package:

```bash
go test ./src/codeforces/set1/set18/set185/set1857/g/
```

Run one sample test inside a package:

```bash
go test ./src/codeforces/set1/set18/set185/set1857/g/ -run TestSample1
```

Running `go test ./...` is intentionally not the default workflow; this repository contains thousands of packages, so focused package tests are the normal development path. CI runs `go test -race` only on the packages whose Go files changed.

## Maintenance

Regenerate the public indexes:

```bash
go run ./tools/indexgen
```

List solution packages that are not yet in the learning timeline:

```bash
python3 tools/timeline/discover.py --repo .
```

Test the maintenance tools:

```bash
go test ./tools/indexgen
python3 -m unittest discover -s tools/timeline
```

## Conventions

- Solution packages are self-contained and do not import shared helper packages.
- I/O helpers are copied into each package when needed.
- `drive` handles exactly one test case, and each `TestSampleN` covers one case.
- Local statement or explanation files live beside the solution as `problem.md`, `readme.md`, or `README.md`.
- New documentation should describe the accepted reasoning in the same notation used by the local solution.

The full package layout and template are in [AGENTS.md](AGENTS.md).

## License

Apache License 2.0. See [LICENSE](LICENSE).
