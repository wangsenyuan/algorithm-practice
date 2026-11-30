# C. Array Splitting

[Problem link](https://codeforces.com/problemset/problem/1197/C)

## Problem

You are given a strictly increasing array `a` of length `n`. Split it into
exactly `k` non-empty contiguous subarrays. The cost of each subarray is its
maximum element minus its minimum element.

Find the minimum possible sum of the subarray costs.

## Constraints

- `1 <= k <= n <= 3 * 10^5`
- `0 <= a_i <= 10^9`
- `a_i < a_(i+1)` for every valid `i`.

## Input

The first line contains `n` and `k`. The second line contains the `n` elements
of the array.

## Output

Print the minimum possible sum of costs.

## Sample

```text
Input
5 3
1 3 5 6 8

Output
3
```

## Status

The I/O and sample test are in place. `solve` is left as a TODO.
