# B. Merge to Match

[Problem link](https://codeforces.com/problemset/problem/2248/B)

**Contest:** [Codeforces Round 1113 (Div. 2)](https://codeforces.com/contest/2248)

time limit per test: 1.5 seconds

memory limit per test: 256 megabytes

## Problem

You are given integer arrays `a` and `b`, of lengths `n` and `m`. All values
across both arrays are distinct.

You may repeatedly choose two values `x <= y` from `a`, remove them, and insert
one integer `z` satisfying `x <= z <= y`. Once the operations are complete,
you may reorder `a`.

Determine whether it is possible for the resulting array to equal `b`.

## Constraints

- `1 <= t <= 10^4`
- `1 <= n, m <= 2 * 10^5`
- `1 <= a_i, b_i <= 10^9`
- All `n + m` values are distinct.
- The sum of `n` over all test cases does not exceed `2 * 10^5`.
- The sum of `m` over all test cases does not exceed `2 * 10^5`.

## Input

The first line contains `t`, the number of test cases.

Each test case consists of:
- Two integers `n` and `m`.
- `n` integers describing array `a`.
- `m` integers describing array `b`.

## Output

For each test case, print `YES` if `a` can be transformed into `b`, and `NO`
otherwise. The answer is case-insensitive.

## Sample

```text
Input
11
2 1
1 3
2
3 2
1 3 5
2 4
4 2
1 3 5 7
4 6
4 2
2 5 8 11
1 10
4 2
1 4 7 9
3 10
5 2
10 1 100 6 4
90 5
6 3
1 4 10 20 30 40
3 15 35
4 2
1 2 3 100
4 5
7 3
1 8 3 30 18 12 25
2 15 28
4 1
1 2 3 5
4
4 2
1 3 5 6
2 4

Output
YES
NO
YES
NO
NO
YES
YES
NO
YES
YES
YES
```

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
