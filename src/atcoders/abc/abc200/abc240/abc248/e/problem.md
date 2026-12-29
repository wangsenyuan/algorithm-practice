# E. K-colinear Line

[Problem link](https://atcoder.jp/contests/abc248/tasks/abc248_e)

**Contest:** [UNIQUE VISION Programming Contest 2022 (AtCoder Beginner Contest 248)](https://atcoder.jp/contests/abc248)

time limit: 2 seconds

memory limit: 1024 MiB

score: 500 points

## Problem

You are given `N` points in the coordinate plane. For each `1 ≤ i ≤ N`, the `i`-th point is at the coordinates `(X_i, Y_i)`.

Find the number of lines in the plane that pass through `K` or more of the `N` points. If there are infinitely many such lines, print `Infinity`.

## Constraints

- `1 ≤ K ≤ N ≤ 300`
- `|X_i|, |Y_i| ≤ 10^9`
- `X_i ≠ X_j` or `Y_i ≠ Y_j` if `i ≠ j`
- All values in the input are integers

## Input

```text
N K
X_1 Y_1
X_2 Y_2
...
X_N Y_N
```

## Output

Print the number of lines that pass through `K` or more of the `N` points, or `Infinity` if there are infinitely many such lines.

## Sample Input 1

```text
5 2
0 0
1 0
0 1
-1 0
0 -1
```

## Sample Output 1

```text
6
```

The six lines `x = 0`, `y = 0`, `y = x ± 1`, and `y = -x ± 1` satisfy the requirement. For example, `x = 0` passes through the first, third, and fifth points.

## Sample Input 2

```text
1 1
0 0
```

## Sample Output 2

```text
Infinity
```

Infinitely many lines pass through the origin.

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
