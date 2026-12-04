# D. Simons and Beating Peaks

[Problem link](https://codeforces.com/problemset/problem/2205/D)

**Contest:** [Codeforces Round 1083 (Div. 2)](https://codeforces.com/contest/2205)

time limit per test: 2 seconds

memory limit per test: 512 megabytes

input: standard input

output: standard output

## Problem

An array `b` of length `m` is cool when no index `i` (`1 < i < m`) satisfies `b_i = max(b_{i-1}, b_i, b_{i+1})`.

Simons has a permutation `a` of length `n`. While the array is not cool, he must do this operation:

- Choose an index `i` (`1 < i < n`) with `a_i = max(a_{i-1}, a_i, a_{i+1})`.
- Remove either `a_{i-1}` or `a_{i+1}`. The two sides of the gap are joined.

Print the minimum number of operations.

## Constraints

- `1 ≤ t ≤ 50000`
- `3 ≤ n ≤ 500000`
- `a` is a permutation of `1 .. n`
- the sum of `n` over all test cases does not exceed `500000`

## Input

The first line contains `t`.

Each test case is two lines: `n`, then `a_1 ... a_n`.

## Output

For each test case print one integer, the minimum number of operations.

## Sample Input 1

```text
3
1 2 3
```

## Sample Output 1

```text
0
```

The array is already cool.

## Sample Input 2

```text
5
4 1 3 2 5
```

## Sample Output 2

```text
1
```

Index `3` is a local maximum (`3 = max(1, 3, 2)`). Remove `a_2 = 1`. The array becomes `[4, 3, 2, 5]`, which is cool.

## Sample Input 3

```text
6
4 5 3 6 2 1
```

## Sample Output 3

```text
3
```

One sequence is: remove `4` to get `[5, 3, 6, 2, 1]`, remove `3` to get `[5, 6, 2, 1]`, then remove `5` to get `[6, 2, 1]`.

## Sample Input 4

```text
7
6 5 1 7 4 2 3
```

## Sample Output 4

```text
3
```

## Sample Input 5

```text
15
7 4 10 12 9 14 5 3 8 11 1 15 2 13 6
```

## Sample Output 5

```text
9
```

## Solution

最终留下的序列没有内部山峰，所以它先严格下降，再严格上升。下降或上升的一侧可以是空的，单调序列也算。最小值所在的位置是谷底。

操作删的是山峰旁边较小的邻居，山峰自己还在。因此不是每个谷形子序列都能通过操作得到。`[1, 2, 5, 3, 4, 6]` 里，`1, 2, 3, 4, 6` 本身已经没有山峰，但 `5` 是唯一的山峰，第一次只能删 `2` 或 `3`。比 `5` 大的只有最右边的 `6`，它当不了内部山峰，所以 `5` 删不掉。最少要删 `2` 个。

### 谷底一侧留下什么

选定谷底之后，它每一侧都反复做同一件事：

- 取这一段的最大值，它一定留下，并且成为这一侧的外端。
- 最大值远离谷底的那一侧全部删掉。谷底在左边时，删的是它的右边；谷底在右边时，删的是它的左边。
- 只在谷底和这个最大值之间继续。

`[1, 2, 5, 3, 4, 6]` 把谷底放在 `1`，右边是 `[2, 5, 3, 4, 6]`。最大值 `6` 的右边是空的。再看 `[2, 5, 3, 4]`，最大值是 `5`，它右边的 `3`、`4` 删掉。左边只剩 `2`。留下 `1, 2, 5, 6`，删除 `2` 个。

把谷底改放在 `3`：左边 `[1, 2, 5]` 的最大值是 `5`，它左边的 `1`、`2` 删掉；右边留下 `4, 6`。得到 `5, 3, 4, 6`，也是删除 `2` 个。

每个位置都试一次当谷底，两侧删除个数相加，取最小值。

### 用递减栈计数

从左往右扫。栈里放一个比所有值都大的哨兵，下面是严格递减的保留元素。遇到 `a[i]` 时，把栈顶比它小的全部弹掉，再把 `a[i]` 压入。被弹掉的就是被这个更大的值挡住、不能留下的元素。

处理完下标 `i` 时，栈里除哨兵以外的个数就是谷底放在 `i` 时、`0..i` 这段能留下的个数。看过 `i+1` 个元素，所以左侧删除个数是

```text
dl[i] = (i + 1) - (len(stack) - 1)
```

从右往左用另一支栈得到 `dr[i]`。答案是所有 `dl[i] + dr[i]` 的最小值。

每个元素最多进栈、出栈一次，单组是 `O(n)`。全部测试的 `n` 之和不超过 `5·10^5`。

