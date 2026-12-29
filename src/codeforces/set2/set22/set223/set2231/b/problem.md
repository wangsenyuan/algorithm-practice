# B. Another Sorting Problem

[Problem link](https://codeforces.com/problemset/problem/2231/B)

**Contest:** [Codeforces Round 1099 (Div. 2)](https://codeforces.com/contest/2231)

time limit per test: 1.5 seconds

memory limit per test: 256 megabytes

input: standard input

output: standard output

## Problem

You are given an array `a_1, a_2, ..., a_n`. You can perform the following operation on this array at most once:

- Choose a positive integer `k`, as well as a subsequence `b_1, b_2, ..., b_m` of the array `a`, and add `k` to each element of this subsequence. That is, for each `i` perform `a_{b_i} := a_{b_i} + k`.

A sequence `b` is a subsequence of a sequence `a` if `b` can be obtained from `a` by deleting several (possibly zero or all) elements from arbitrary positions. In the operation above, the values `b_i` are the positions of the chosen elements.

Determine whether it is possible to sort the array in nondecreasing order by performing this operation at most once.

## Constraints

- `1 ≤ t ≤ 10^4`
- `1 ≤ n ≤ 2 · 10^5`
- `1 ≤ a_i ≤ 10^9`
- The sum of `n` over all test cases does not exceed `2 · 10^5`
- All values in the input are integers

## Input

Each test contains multiple test cases. The first line contains the number of test cases `t`. The description of the test cases follows.

The first line of each test case contains one integer `n`, the length of the array `a`.

The second line of each test case contains `n` integers `a_1, a_2, ..., a_n`.

## Output

For each test case, print `Yes` if it is possible to sort the array by performing the operation at most once. Otherwise, print `No`. The answer may be printed in any case.

## Sample Input 1

```text
4
1 2 3 4
```

## Sample Output 1

```text
YES
```

The array is already sorted, so the operation does not need to be performed.

## Sample Input 2

```text
5
10 5 9 4 4
```

## Sample Output 2

```text
NO
```

It can be shown that it is impossible to sort the array using such an operation.

## Sample Input 3

```text
7
8 3 9 4 10 5 11
```

## Sample Output 3

```text
YES
```

Choose `k = 6` and the positions `[2, 4, 6]`. After the operation, the array becomes `[8, 9, 9, 10, 10, 11, 11]`.

## Sample Input 4

```text
6
5 3 10 5 9 7
```

## Sample Output 4

```text
NO
```

## Sample Input 5

```text
3
2 1 1
```

## Sample Output 5

```text
YES
```

## Sample Input 6

```text
5
2 1 1 2 1
```

## Sample Output 6

```text
YES
```

## Sample Input 7

```text
3
3 1 2
```

## Sample Output 7

```text
YES
```

## Sample Input 8

```text
5
2 1 2 3 1
```

## Sample Output 8

```text
NO
```

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
