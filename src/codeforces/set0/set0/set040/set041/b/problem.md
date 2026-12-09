# B. Martian Dollar

[Problem link](https://codeforces.com/problemset/problem/41/B)

**Contest:** [Codeforces Beta Round 40 (Div. 2)](https://codeforces.com/contest/41)

time limit per test: 2 seconds

memory limit per test: 256 megabytes

input: standard input

output: standard output

## Problem

Vasya knows the Martian dollar price in bourles for the next `n` days. On day `i` the buy price and the sell price of one dollar are both `a_i`. He starts with `b` bourles.

He may buy an integer number of dollars on one day and sell all of them on a later day. He does this at most once. Find the maximum number of bourles he can have at the end of day `n`.

## Constraints

- `1 ≤ n, b ≤ 2000`
- `1 ≤ a_i ≤ 2000`

## Input

The first line contains `n` and `b`.

The second line contains `a_1 a_2 ... a_n`.

## Output

Print one integer, the maximum amount of bourles.

## Sample Input 1

```text
2 4
3 7
```

## Sample Output 1

```text
8
```

Buy one dollar on day 1 for `3` bourles and sell it on day 2 for `7`. He has `4 - 3 + 7 = 8` bourles.

## Sample Input 2

```text
4 10
4 3 2 1
```

## Sample Output 2

```text
10
```

The price never rises, so he keeps the original `10` bourles.

## Sample Input 3

```text
4 10
4 2 3 1
```

## Sample Output 3

```text
15
```

Buy five dollars on day 2 at price `2` and sell them on day 3 at price `3`.

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
