# E. Interesting Ratio

[Problem link](https://codeforces.com/problemset/problem/2091/E)

**Contest:** [Codeforces Round 1013 (Div. 3)](https://codeforces.com/contest/2091)

time limit per test: 2 seconds

memory limit per test: 256 megabytes

input: standard input

output: standard output

## Problem

Define

```text
F(a, b) = lcm(a, b) / gcd(a, b)
```

A pair `(a, b)` is interesting when `a < b` and `F(a, b)` is prime.

Count the interesting pairs with `1 ≤ a < b ≤ n`.

## Constraints

- `1 ≤ t ≤ 10^3`
- `2 ≤ n ≤ 10^7`
- The sum of `n` over all test cases does not exceed `10^7`

## Input

The first line contains `t`, the number of test cases.

Each test case is one line with a single integer `n`.

## Output

For each test case, print the number of interesting pairs.

## Sample Input 1

```text
5
```

## Sample Output 1

```text
4
```

## Sample Input 2

```text
10
```

## Sample Output 2

```text
11
```

## Sample Input 3

```text
34
```

## Sample Output 3

```text
49
```

## Sample Input 4

```text
10007
```

## Sample Output 4

```text
24317
```

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
