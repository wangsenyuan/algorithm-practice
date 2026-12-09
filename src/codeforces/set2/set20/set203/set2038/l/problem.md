# L. Bridge Renovation

[Problem link](https://codeforces.com/problemset/problem/2038/L)

**Contest:** 2024-2025 ICPC, NERC, Southern and Volga Russian Regional Contest

time limit per test: 2 seconds

memory limit per test: 512 megabytes

## Problem

There are three bridges of equal length, with widths `18`, `21`, and `25`
units. For each bridge, Monocarp needs `n` planks whose lengths match that
bridge's width. Thus, he needs `n` pieces of length `18`, `n` of length `21`,
and `n` of length `25`.

The available planks have standard length `60`. They may be cut into smaller
pieces, but pieces cannot be joined together. Find the minimum number of
standard planks needed to obtain all required pieces.

## Constraints

- `1 <= n <= 1000`

## Input

The only line contains `n`, the number of planks needed for each bridge.

## Output

Print the minimum number of standard planks of length `60` needed.

## Samples

### Sample 1

```text
Input
1

Output
2
```

### Sample 2

```text
Input
3

Output
4
```

### Sample 3

```text
Input
1000

Output
1167
```

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
