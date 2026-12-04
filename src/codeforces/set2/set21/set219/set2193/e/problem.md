# E. Product Queries

[Problem link](https://codeforces.com/problemset/problem/2193/E)

## Problem

You are given an array `a` of length `n`. For every integer `i` from `1` to
`n`, find the minimum number of elements that must be selected from `a` so
that their product is exactly `i`. The same array element may be selected more
than once, but at least one element must be selected.

Output `-1` if it is impossible to obtain the product.

## Constraints

- `1 <= t <= 10^4`
- `1 <= n <= 3 * 10^5`
- `1 <= a_i <= n`
- The sum of `n` over all test cases does not exceed `3 * 10^5`.

## Input

The first line contains `t`, the number of test cases. Each test case consists
of `n`, followed by the `n` elements of array `a`.

## Output

For each test case, output `n` integers. The `i`-th integer is the minimum
number of selected elements whose product is `i`, or `-1` if no such
selection exists.

## Sample

```text
Input
6
8
3 2 2 3 7 3 6 7
5
1 2 3 4 5
3
1 1 1
10
2 1 2 1 3 5 5 7 7 7
4
1 1 2 2
1
1

Output
-1 1 1 2 -1 1 1 3
1 1 1 1 1
1 -1 -1
1 1 1 2 1 2 1 3 2 2
1 1 -1 2
1
```

## Status

The I/O and sample tests are in place. `solve` is left as a TODO.
