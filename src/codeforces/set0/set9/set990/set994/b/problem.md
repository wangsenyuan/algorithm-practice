# B. Knights of a Polygonal Table

[Problem link](https://codeforces.com/problemset/problem/994/B)

**Contest:** [Codeforces Round 488 by NEAR (Div. 2)](https://codeforces.com/contest/994)

time limit per test: 1 second

memory limit per test: 256 megabytes

input: standard input

output: standard output

## Problem

There are `n` knights. Knight `i` has power `p_i` and `c_i` coins. All powers are distinct.

A knight can kill another knight only when his power is strictly greater. He may kill at most `k` other knights, and after each kill he takes all of that knight's coins.

For each knight, compute the maximum number of coins he can have if only he kills other knights.

## Constraints

- `1 ≤ n ≤ 10^5`
- `0 ≤ k ≤ min(n - 1, 10)`
- `1 ≤ p_i ≤ 10^9`
- All `p_i` are distinct
- `0 ≤ c_i ≤ 10^9`

## Input

The first line contains `n` and `k`.

The second line contains `p_1, p_2, ..., p_n`.

The third line contains `c_1, c_2, ..., c_n`.

## Output

Print `n` integers: the maximum coins each knight can obtain.

## Sample Input 1

```text
4 2
4 5 9 7
1 2 11 33
```

## Sample Output 1

```text
1 3 46 36
```

The first knight is the weakest and keeps his `1` coin. The second knight kills the first and gets `3`. The third knight kills the second and the fourth and gets `2 + 11 + 33 = 46`. The fourth knight kills the first and the second and gets `33 + 1 + 2 = 36`.

## Sample Input 2

```text
5 1
1 2 3 4 5
1 2 3 4 5
```

## Sample Output 2

```text
1 3 5 7 9
```

## Sample Input 3

```text
1 0
2
3
```

## Sample Output 3

```text
3
```

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
