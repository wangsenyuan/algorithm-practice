# C. Far Cities

[Problem link](https://codeforces.com/problemset/problem/2258/C)

**Contest:** [Codeforces Round 1118 (Div. 2)](https://codeforces.com/contest/2258)

time limit per test: 2 seconds

memory limit per test: 256 megabytes

input: standard input

output: standard output

**This is an interactive problem.**

## Problem

There is a hidden tree with `n` vertices. A query chooses vertices `u`, `v` and an integer `d`. The grader replies `1` when `dist(u, v) >= d`, and `0` otherwise. Distance is the number of edges on the unique path.

Find the length of the diameter and any two vertices at that distance. Use at most `3n` queries. The answer line does not count as a query. The tree is fixed before the queries begin.

## Constraints

- `1 ≤ t ≤ 500`
- `2 ≤ n ≤ 1000`
- the sum of `n` over all test cases does not exceed `1000`
- a query must use `1 ≤ u, v ≤ n` and `0 ≤ d ≤ n`
- the answer `! u v d` must use `1 ≤ u, v ≤ n` and `0 ≤ d ≤ n - 1`

## Interaction

The first line contains `t`. Each test case then gives a single integer `n`.

- Query: `? u v d`
- Answer: `! u v d`, where `d = dist(u, v)` is the diameter length

Flush after every line. If a read returns `-1`, exit immediately.

## Sample 1

Hidden edges: `(1, 2), (2, 3), (3, 4)`.

The diameter joins `1` and `4` and has length `3`.

## Sample 2

Hidden edge: `(1, 2)`.

The only answer is `! 1 2 1`.

## Sample 3

Hidden edges: `(1, 2), (1, 3), (1, 4)`.

The diameter has length `2`. Any two leaves are valid, including `! 4 2 2` and `! 3 4 2`.

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
