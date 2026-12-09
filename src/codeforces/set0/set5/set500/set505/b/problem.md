# B. Mr. Kitayuta's Colorful Graph

[Problem link](https://codeforces.com/problemset/problem/505/B)

**Contest:** [Codeforces Round 287 (Div. 2)](https://codeforces.com/contest/505)

time limit per test: 1 second

memory limit per test: 256 megabytes

## Problem

An undirected graph has `n` vertices and `m` edges. Each edge has a color.
For each query `(u, v)`, count how many colors have a path connecting `u` and
`v` using only edges of that color.

## Constraints

- `2 <= n <= 100`
- `1 <= m <= 100`
- `1 <= a_i < b_i <= n`
- `1 <= c_i <= m`
- `1 <= q <= 100`
- The vertices in each query are distinct.
- Multiple edges between two vertices are allowed, but not multiple edges of
  the same color between the same pair.

## Input

The first line contains `n` and `m`.

Each of the next `m` lines contains an edge `a_i b_i c_i`.

The next line contains `q`, followed by `q` lines each containing a query
`u_i v_i`.

## Output

For each query, print the number of colors that connect the two vertices.

## Samples

### Sample 1

```text
Input
4 5
1 2 1
1 2 2
2 3 1
2 3 3
2 4 3
3
1 2
3 4
1 4

Output
2
1
0
```

### Sample 2

```text
Input
5 7
1 5 1
2 5 1
3 5 1
4 5 1
1 2 2
2 3 2
3 4 2
5
1 5
5 1
2 5
1 5
1 4

Output
1
1
1
1
2
```

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
