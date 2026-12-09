# A. Sorting by Subsequences

[Problem link](https://codeforces.com/problemset/problem/843/A)

**Contest:** [AIM Tech Round 4 (Div. 1)](https://codeforces.com/contest/843)

time limit per test: 1 second

memory limit per test: 256 megabytes

input: standard input

output: standard output

## Problem

You are given `n` distinct integers `a_1, a_2, ..., a_n`. Split every element into exactly one subsequence so that the number of subsequences is as large as possible, and sorting the values inside each subsequence makes the whole sequence increasing.

Sorting a subsequence reorders only the values that belong to it, in increasing order, and leaves every other position unchanged.

## Constraints

- `1 ≤ n ≤ 10^5`
- `-10^9 ≤ a_i ≤ 10^9`
- all `a_i` are distinct

## Input

```text
n
a_1 a_2 ... a_n
```

## Output

Print `k`, the maximum number of subsequences.

Then print `k` lines. Line `i` starts with `c_i`, the length of that subsequence, followed by `c_i` indices in the original sequence. Indices are 1-based and may be printed in any order. Every index from `1` to `n` appears exactly once.

Any optimal split is accepted.

## Sample Input 1

```text
6
3 2 1 6 5 4
```

## Sample Output 1

```text
4
2 1 3
1 2
2 4 6
1 5
```

Sorting `{3, 1}` gives `1 2 3 6 5 4`. The singleton `2` stays put. Sorting `{6, 4}` then gives `1 2 3 4 5 6`. The singleton `5` stays put. Other optimal splits may list the same groups in another order.

## Sample Input 2

```text
6
83 -75 -49 11 37 62
```

## Sample Output 2

```text
1
6 1 2 3 4 5 6
```

One subsequence containing every index is optimal here.

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
