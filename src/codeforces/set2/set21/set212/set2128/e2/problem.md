# E2. Submedians (Hard Version)

[Problem link](https://codeforces.com/problemset/problem/2128/E2)

**Contest:** [Codeforces Round 1039 (Div. 2)](https://codeforces.com/contest/2128)

time limit per test: 3 seconds

memory limit per test: 512 megabytes

input: standard input

output: standard output

## Problem

This is the hard version. The only difference is that this version asks for a subarray of every submedian.

An integer `v` is a median of an array `b` of length `m` when both of the following hold:

- `v` is greater than or equal to at least `ceil(m/2)` elements of `b`
- `v` is less than or equal to at least `ceil(m/2)` elements of `b`

For example, the only median of `[9, 3, 7]` is `7`. The medians of `[5, 3, 7, 9]` are `5`, `6`, and `7`. The only median of `[2, 2, 2]` is `2`.

You are given `k` and an array `a_1, ..., a_n` with values between `1` and `n`. An integer `v` from `1` to `n` is a submedian when some subarray `[a_l, ..., a_r]` has length at least `k` and has `v` as a median.

Print every submedian exactly once, together with any pair `(l, r)` for it.

## Constraints

- `1 ≤ t ≤ 50000`
- `1 ≤ k ≤ n ≤ 300000`
- `1 ≤ a_i ≤ n`
- the sum of `n` over all test cases does not exceed `300000`

## Input

The first line contains `t`.

Each test case is two lines: `n k`, then `a_1 ... a_n`.

## Output

For each test case print `c`, the number of submedians. Then print `c` lines `v_i l_i r_i`. The values `v_i` are distinct, each subarray has length at least `k`, and `v_i` is a median of that subarray. Order does not matter. Any valid pairs are accepted.

## Sample Input 1

```text
4 3
4 1 2 4
```

## Sample Output 1

```text
3
2 1 4
3 1 4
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
3
1 4 5
2 1 5
3 3 4
```

One possible choice is `[2, 1]` (medians `1` and `2`), the whole array (median `2`), and `[3, 2]` (medians `2` and `3`). No subarray of length at least `2` has median `4` or `5`.

## Sample Input 3

```text
5 3
1 2 3 2 1
```

## Sample Output 3

```text
1
2 2 4
```

## Sample Input 4

```text
5 3
1 1 2 5 3
```

## Sample Output 4

```text
3
1 1 3
2 2 4
3 3 5
```

## Sample Input 5

```text
1 1
1
```

## Sample Output 5

```text
1
1 1 1
```

## Sample Input 6

```text
2 1
2 1
```

## Sample Output 6

```text
2
1 1 2
2 1 2
```

## Sample Input 7

```text
4 1
1 2 1 3
```

## Sample Output 7

```text
3
1 1 1
2 2 2
3 4 4
```

## Solution

`v` 是长度为 `m` 的子数组的中位数，当且仅当至少 `ceil(m/2)` 个元素 `≥ v`，并且至少 `ceil(m/2)` 个元素 `≤ v`。所有 submedian 恰好是一个闭区间 `[v0, v1]`。先用 Easy Version 的二分求出两端和各一个证据区间，再把 `v1` 的区间一步一步挪到 `v0` 的区间，沿途给每个整数记下第一次覆盖它的 `[l, r]`。

### 最大的 v1

某个子数组能让 `v` 成立，同一段里 `≥ v` 的元素也都 `≥ v-1`，所以对最大值二分。

检查时只看一侧。把 `≥ v` 记成 `+1`，其余记成 `-1`，子段和是 `2·ge - m`。前缀和与下标同奇偶，子段和也就与长度同奇偶：

- 长度是偶数时，和 `≥ 0` 就是 `ge ≥ m/2`。
- 长度是奇数时，和不可能是 0，和 `≥ 0` 就是和 `≥ 1`，也就是 `ge ≥ ceil(m/2)`。

于是只要存在长度至少 `k` 的子段，其和 `≥ 0`。`pref[0] = 0`，扫右端点 `r`，维护 `j ≤ r-k` 的最小前缀。`pref[r]` 不小于这个最小值时，`j+1 .. r` 就是证据区间。

这个最大的 `v1` 自动满足另一侧。设证据段里严格大于 `v1` 的元素有 `t` 个。另一侧失败意味着 `t ≥ ceil(m/2)`，这些元素都 `≥ v1+1`，同一段会让 `v1+1` 也通过检查。

`[4, 1, 2, 4]`、`k = 3` 时，`v = 4` 的变换是 `+1, -1, -1, +1`，前缀是 `0, 1, 0, -1, 0`。`r = 4` 时 `pref[4] = 0`，左边的最小前缀也是 `0`，证据区间是 `[1, 4]`。

### 最小的 v0

把每个 `a_i` 换成 `b_i = n+1-a_i`。对同一段下标，

```text
a_i ≥ v    等价于    b_i ≤ n+1-v
a_i ≤ v    等价于    b_i ≥ n+1-v
```

两侧的计数正好互换，所以 `v` 是原数组某段的中位数，当且仅当 `n+1-v` 是 `b` 的同一段的中位数。`b` 的最大 submedian 记为 `v'`，证据下标记为 `[l0, r0]`，则

```text
v0 = n+1-v'
```

`[4, 1, 2, 4]` 变成 `[1, 4, 3, 1]`。它的最大 submedian 是 `3`，证据区间是 `[1, 3]`，所以 `v0 = 2`。原数组的 `[4, 1, 2]` 长度是 3，`≥ 2` 的有 4 和 2，`≤ 2` 的有 1 和 2，`2` 确实是中位数。

### [v0, v1] 没有空洞

把一段按升序写成 `b1 ≤ ... ≤ bm`。中位数恰好是从 `b[ceil(m/2)]` 到 `b[floor(m/2)+1]` 的每个整数，包括两端之间没有在数组里出现的值。`[4, 1, 2, 4]` 排序后是 `1, 2, 4, 4`，下标 2 和 3 是 `2` 和 `4`，所以 `2, 3, 4` 都是中位数。`3` 并不是数组里的元素。

往这段里加一个数，新旧中位数集合一定有交。删掉一个数是它的逆操作，同样有交。

长度 `m = 2t-1` 时，唯一的中位数是 `b[t]`。加入 `x` 后长度变成 `2t`，中位数是新序列的 `c[t] .. c[t+1]`。

- `x ≤ b[t]`：原来 `≥ b[t]` 的 `t` 个数仍是最大的 `t` 个，`c[t+1] = b[t]`，并且 `c[t] ≤ b[t]`。
- `x ≥ b[t]`：原来 `≤ b[t]` 的 `t` 个数仍是最小的 `t` 个，`c[t] = b[t]`，并且 `c[t+1] ≥ b[t]`。

两种情况下 `b[t]` 都还在新区间里。

长度 `m = 2t` 时，旧中位数是 `[b[t], b[t+1]]` 里的每个整数。加入 `x` 后只剩下一个中位数 `c[t+1]`，它落在这个区间内：

- `x ≤ b[t]`：严格小于 `b[t]` 的至多 `t-1` 个，所以 `c[t+1] ≥ b[t]`；原来从 `b[t+1]` 往上有 `t` 个，所以 `c[t+1] ≤ b[t+1]`。
- `x ≥ b[t+1]` 是对称的。
- `b[t] < x < b[t+1]`：两边各有 `t` 个数把 `x` 夹住，`c[t+1] = x`。

因此任意一条「每次只加减一个元素」的区间路径上，中位数集合连成一片。路径的起点包含 `v1`，终点包含 `v0`，中间每个整数都会出现。

### 区间可以有 n 这么长

`k = 1`、`a = [1, n]` 时，单点 `[n]` 的中位数是 `n`，单点 `[1]` 的中位数是 `1`。整段长度是 2，两侧各只要 1 个元素，所以 `1, 2, ..., n` 全是 submedian。对每个 `v` 再做一次 `O(n)` 的前缀检查是 `O(n²)`。`n = 3·10^5` 时走不动。输出本身可以有 `n` 行，构造必须摊到每个 `v` 只花常数时间。

### 把区间从 v1 挪到 v0

两个证据区间的长度都至少是 `k`。从 `[l1, r1]` 出发：

1. `l > l0` 时把 `l` 减 1，`r < r0` 时把 `r` 加 1。这一段只加长。
2. 加完以后，当前区间包含 `[l0, r0]`，长度至少是目标区间的长度，因此仍至少是 `k`。
3. 再把 `l` 加到 `l0`、把 `r` 收到 `r0`。收缩时当前区间仍然包住目标，长度不会降到 `k` 以下。

每一步只加入或删除一个 `a[i]`。以 `n = 5`、`k = 1`、`a = [1, 5]` 为例。`v1 = 5` 的证据是下标 `[2, 2]`，`v0 = 1` 的证据是 `[1, 1]`。

- 起点 `[2, 2]` 只有 `5`，先记下 `5`。
- `l` 从 2 收到 1，窗口变成 `[1, 5]`。排序后是 `1, 5`，中位数是 `1, 2, 3, 4, 5`。新出现的 `1, 2, 3, 4` 都用这段。
- 再删掉右边的 `5`，回到 `[1, 1]`。`1` 已经记过了。

### 用两个堆维护当前中位数

窗口里较小的 `ceil(m/2)` 个放进大根堆 `lo`，较大的 `floor(m/2)` 个放进小根堆 `hi`。

- `m` 是奇数时 `lo` 比 `hi` 多一个，上下界都是 `lo` 的堆顶。
- `m` 是偶数时下界是 `lo` 的堆顶，上界是 `hi` 的堆顶。

删除的是任意一个已经在窗口里的值，堆里用计数做懒删除：计数减到 0 的堆顶才真正弹掉。加入时，值不超过 `lo` 的堆顶就进 `lo`，否则进 `hi`，然后把大小调整回上面的比例。从一边移到另一边时，堆顶之间的大小关系保持不变。每步 `O(log n)`。

### 只记录新覆盖到的值

起点区间的最大中位数就是 `v1`，它的中位数集合是 `[low, v1]`。之后每加一个相交的区间，并集仍然是包含 `v1` 的一整段，而且不会超过 `v1`，所以只会向下延长。设当前已经覆盖了 `[cur, v1]`，新窗口的中位数是 `[low, high]`：

- 它和上一段有交，而上一段的中位数已经落在 `[cur, v1]` 里，所以新区间也和 `[cur, v1]` 相交，`high ≥ cur` 在 `low < cur` 时成立。
- 这时新出现的是 `[low, cur-1]`，全部落在这个窗口里。用当前的 `[l, r]` 记下它们，然后令 `cur = low`。

每个 `v` 只写一次。两条二分是 `O(n log n)`，路径上有 `O(n)` 次堆操作，记录答案是 `O(v1-v0)`。全部测试的 `n` 之和不超过 `3·10^5`。
