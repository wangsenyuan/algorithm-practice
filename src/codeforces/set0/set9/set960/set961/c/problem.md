# C. Chessboard

[Problem link](https://codeforces.com/problemset/problem/961/C)

**Contest:** [Educational Codeforces Round 41 (Rated for Div. 2)](https://codeforces.com/contest/961)

time limit per test: 1 second

memory limit per test: 256 megabytes

input: standard input

output: standard output

## Problem

Magnus's chessboard broke into four pieces, each of size `n` by `n`. `n` is always odd. Some squares have the wrong color: `1` is black and `0` is white.

Recolor the minimum number of squares so the four pieces can form a valid `2n` by `2n` chessboard. In a valid board every square differs in color from each square that shares a side. Pieces may be moved, but not rotated or flipped.

## Constraints

- `1 ≤ n ≤ 100`
- `n` is odd
- each piece is an `n` by `n` grid of `0` and `1`

## Input

The first line contains `n`.

Then four pieces follow. Each piece is `n` lines of `n` characters. Pieces are separated by an empty line.

## Output

Print one integer, the minimum number of squares to recolor.

## Sample Input 1

```text
1
0

0

1

0
```

## Sample Output 1

```text
1
```

## Sample Input 2

```text
3
101
010
101

101
000
101

010
101
011

010
101
010
```

## Sample Output 2

```text
2
```

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
