# A. Save the problem!

[Problem link](https://codeforces.com/problemset/problem/865/A)

**Contest:** [MemSQL Start[c]UP 3.0 - Round 2](https://codeforces.com/contest/865)

time limit per test: 2 seconds

memory limit per test: 256 megabytes

input: standard input

output: standard output

## Problem

The original task counts the ways to make an amount of change. Given coin denominations and an amount `N`, two ways are different when they use a different number of at least one denomination. Order does not matter.

The test cases for that task were lost. The input is the desired number of ways `A`. Print any test case whose number of ways is exactly `A`. At least one such test case always exists.

## Constraints

- `1 ≤ A ≤ 10^5`
- The printed amount `N` satisfies `1 ≤ N ≤ 10^6`
- The number of denominations `M` satisfies `1 ≤ M ≤ 10`
- Each denomination `D_i` satisfies `1 ≤ D_i ≤ 10^6`
- All denominations are distinct

## Input

One integer `A`.

## Output

The first line contains `N` and `M`. The second line contains the `M` denominations in any order.

## Sample Input 1

```text
18
```

## Sample Output 1

```text
30 4
1 5 10 25
```

There are 18 ways to make 30 with denominations 1, 5, 10, and 25. Any other valid test case is also accepted.

## Sample Input 2

```text
3
```

## Sample Output 2

```text
20 2
5 2
```

## Sample Input 3

```text
314
```

## Sample Output 3

```text
183 4
6 5 2 139
```

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
