# F. Modulo and Counting

[Problem link](https://codeforces.com/problemset/problem/2278/F)

**Contest:** [Codeforces Round 1131 (Div. 3)](https://codeforces.com/contest/2278)

time limit per test: 2 seconds

memory limit per test: 512 megabytes

input: standard input

output: standard output

## Problem

You are given two integers `n` and `m`.

An array `a` of length `n` is good when both of these hold:

- `m + 2 ≥ a_1 ≥ a_2 ≥ ... ≥ a_{n-1} ≥ a_n ≥ 1`
- `(a_1 mod a_2) + (a_2 mod a_3) + ... + (a_{n-1} mod a_n) = m`

Count the good arrays. The answer can be large, so print it modulo `998244353`.

## Constraints

- `1 ≤ t ≤ 2000`
- `2 ≤ n ≤ 4000`
- `1 ≤ m ≤ 4000`
- The sum of `n` over all test cases does not exceed `4000`
- The sum of `m` over all test cases does not exceed `4000`

## Input

The first line contains `t`, the number of test cases.

Each test case is one line with two integers `n` and `m`.

## Output

For each test case, print the number of good arrays modulo `998244353`.

## Sample Input 1

```text
3 1
```

## Sample Output 1

```text
3
```

The good arrays are `[3, 2, 1]`, `[3, 2, 2]`, and `[3, 3, 2]`.

## Sample Input 2

```text
3 2
```

## Sample Output 2

```text
1
```

The only good array is `[4, 3, 2]`.

## Sample Input 3

```text
6 7
```

## Sample Output 3

```text
60
```

## Sample Input 4

```text
41 67
```

## Sample Output 4

```text
972763487
```

## Sample Input 5

```text
998 244
```

## Sample Output 5

```text
288208692
```

## Sample Input 6

```text
353 420
```

## Sample Output 6

```text
566410295
```

## Solution

For `x ≥ y ≥ 1`, write `x mod y = x - k·y` with `k = floor(x / y) ≥ 1`. Then

```text
(x - y) - (x mod y) = (k - 1)·y
```

Summing this over the array gives

```text
a_1 - a_n - m = sum (k_i - 1)·a_{i+1}
```

The right side is at least `0`. The left side is at most `(m + 2) - 1 - m = 1`, so the excess is `0` or `1`.

If the excess is `0`, every step has `a_i < 2·a_{i+1}` and `a_1 - a_n = m`. A step from `x ≥ 2` down to `1` already contributes excess `x - 1 ≥ 1`, so this case cannot end at `1`. The only remaining possibility is `a_1 = m + 2` and `a_n = 2`.

If the excess is `1`, then `a_1 = m + 2` and `a_n = 1`. The drop onto `1` must come from `2`, because a drop from `x ≥ 3` contributes excess at least `2`. Before that drop, every step again has `a_i < 2·a_{i+1}`, and after it the rest of the array is `1`.

So an array is good exactly when `a_1 = m + 2`, the values stay at least `2` and satisfy `a_{i+1} ≤ a_i < 2·a_{i+1}` until the first `2`, and every later value is `1`.

The code counts these arrays from the right. `fp[v]` is the number of valid suffixes whose left value is `v`. A suffix of length `1` is `[1]` or `[2]`, so `fp[1] = fp[2] = 1`.

To extend a suffix on the left by `j`, the old left value `x` must satisfy `x ≤ j`. For `j ≥ 3`, the step also needs `j < 2·x`, so `x` lies in `floor(j / 2) + 1 .. j`. After turning `fp` into prefix sums, that range sum is `fp[j] - fp[j / 2]`. The value `2` may be placed in front of a suffix that starts with `1` or `2`, and after the prefix pass that count is `fp[2]`. The value `1` may be placed only in front of a suffix that starts with `1`, and that count is `fp[1]`.

After `n - 1` extensions the suffix has length `n`. Every good array starts with `m + 2`, so the answer is `fp[m + 2]`. Each extension scans `O(m)` values, and one test costs `O(n·m)`. The sums of `n` and of `m` are both at most `4000`, so the total work stays within the limit.

On `n = 3`, `m = 1`, the three good arrays are `[3, 2, 1]`, `[3, 2, 2]`, and `[3, 3, 2]`. Each starts at `3`, reaches `2` by steps smaller than a doubling, and may then finish with `1`.

## ideas
1. m + 2 >= a1 >= a2 .. >= an >= 1
2. 且 a1 % a2 + a2 % a3 ... = m
3. 如果直接用 dp[i][j][s] 表示到i为止, a[i] = j, 且前i个sum = s来计算, 可计算, 但是内存和时间不够;
4. 如果 a[i] % a[i+1] = a[i] - a[i+1]
5. 那么 a[1] - a[n] = m
6.
