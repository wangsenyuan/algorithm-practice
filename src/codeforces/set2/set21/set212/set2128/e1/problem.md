# E1. Submedians (Easy Version)

[Problem link](https://codeforces.com/problemset/problem/2128/E1)

**Contest:** [Codeforces Round 1039 (Div. 2)](https://codeforces.com/contest/2128)

time limit per test: 3 seconds

memory limit per test: 512 megabytes

input: standard input

output: standard output

## Problem

This is the easy version. The only difference is that this version asks for a subarray of the maximum submedian only.

An integer `v` is a median of an array `b` of length `m` when both of the following hold:

- `v` is greater than or equal to at least `ceil(m/2)` elements of `b`
- `v` is less than or equal to at least `ceil(m/2)` elements of `b`

For example, the only median of `[9, 3, 7]` is `7`. The medians of `[5, 3, 7, 9]` are `5`, `6`, and `7`. The only median of `[2, 2, 2]` is `2`.

You are given `k` and an array `a_1, ..., a_n` with values between `1` and `n`. An integer `v` from `1` to `n` is a submedian when some subarray `[a_l, ..., a_r]` has length at least `k` and has `v` as a median.

At least one submedian always exists. Print the maximum submedian `v_max` and any pair `(l, r)` for it.

## Constraints

- `1 ≤ t ≤ 50000`
- `1 ≤ k ≤ n ≤ 300000`
- `1 ≤ a_i ≤ n`
- the sum of `n` over all test cases does not exceed `300000`

## Input

The first line contains `t`.

Each test case is two lines: `n k`, then `a_1 ... a_n`.

## Output

For each test case print `v_max l r`. The subarray must have length at least `k`, and `v_max` must be one of its medians. Any such pair is accepted.

## Sample Input 1

```text
4 3
4 1 2 4
```

## Sample Output 1

```text
4 1 4
```

The subarrays of length at least `3` are `[4, 1, 2]` (median `2`), `[1, 2, 4]` (median `2`), and `[4, 1, 2, 4]` (medians `2`, `3`, and `4`).

## Sample Input 2

```text
5 2
1 2 3 2 1
```

## Sample Output 2

```text
3 3 4
```

One possible subarray is `[3, 2]`, whose medians are `2` and `3`. No subarray of length at least `2` has median `4` or `5`.

## Sample Input 3

```text
5 3
1 2 3 2 1
```

## Sample Output 3

```text
2 2 4
```

## Sample Input 4

```text
5 3
1 1 2 5 3
```

## Sample Output 4

```text
3 3 5
```

## Sample Input 5

```text
1 1
1
```

## Sample Output 5

```text
1 1 1
```

## Sample Input 6

```text
2 1
2 1
```

## Sample Output 6

```text
2 1 2
```

## Sample Input 7

```text
4 1
1 2 1 3
```

## Sample Output 7

```text
3 4 4
```

## Solution

`v` 是长度为 `m` 的子数组的中位数，当且仅当同时有至少 `ceil(m/2)` 个元素 `≥ v`，以及至少 `ceil(m/2)` 个元素 `≤ v`。最大 submedian 对 `v` 单调：某个子数组能让 `v` 成立，同一段里 `≥ v` 的元素也都 `≥ v-1`。于是二分 `v`。

### 只检查一侧

把 `≥ v` 的位置记成 `+1`，其余记成 `-1`。子段和等于 `2·ge - m`，其中 `ge` 是这段里 `≥ v` 的个数。前缀和与下标同奇偶，所以一段的和与长度同奇偶：

- 长度是偶数时，和 `≥ 0` 就是 `ge ≥ m/2 = ceil(m/2)`。
- 长度是奇数时，和不可能是 0，和 `≥ 0` 就是和 `≥ 1`，也就是 `ge ≥ ceil(m/2)`。

因此只要存在长度至少 `k` 的子段，其和 `≥ 0`。令 `pref[0] = 0`，从左到右扫右端点 `r`，并维护 `j ≤ r-k` 的最小前缀 `pref[j]`。`pref[r] ≥` 这个最小值时，`j+1 .. r` 就是一段合法区间。

### 最大值自动满足另一侧

设二分得到的最大 `v` 落在某段上，这段里严格大于 `v` 的元素有 `t` 个。`≤ v` 的元素就有 `m-t` 个。另一侧失败意味着

```text
m - t < ceil(m/2)
t ≥ floor(m/2) + 1 = ceil(m/2)
```

这 `t` 个元素都 `≥ v+1`，同一段会让 `check(v+1)` 成功，与 `v` 最大矛盾。所以在这个最大 `v` 上，`t ≤ floor(m/2)`，另一侧成立，`v` 就是这段的中位数。

`[1, 5, 6, 7]` 的长度是 4，一半是 2：

- `v = 4`：`≥ 4` 的有 3 个，但 `≤ 4` 的只有 1。严格大于 4 的 3 个都 `≥ 5`，同一段让 `v = 5` 成立。
- `v = 6`：`≥ 6` 的有 6、7，`≤ 6` 的有 1、5、6。严格大于 6 的只有 1 个，不足 2 个。
- `v = 7`：`≥ 7` 的只有 1 个。最大 submedian 是 6。

每组二分 `O(log n)` 次，每次 `O(n)`。全部测试的 `n` 之和不超过 `3·10^5`。
