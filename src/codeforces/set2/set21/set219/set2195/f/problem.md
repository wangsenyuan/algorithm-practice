# F. Parabola Independence

[Problem link](https://codeforces.com/problemset/problem/2195/F)

**Contest:** [Codeforces Round 1080 (Div. 3)](https://codeforces.com/contest/2195)

time limit per test: 3 seconds

memory limit per test: 512 megabytes

input: standard input

output: standard output

## Problem

You are given `n` quadratic functions `f_i(x) = a_i x^2 + b_i x + c_i`.

Two functions are independent when `f(x) ≠ g(x)` for every real `x`. A set is organized when every pair of its functions is independent.

For each `i`, print the size of the largest organized subset of the `n` functions that contains `f_i`.

## Constraints

- `1 ≤ t ≤ 10^4`
- `1 ≤ n ≤ 3000`
- `-10^6 ≤ a_i, b_i, c_i ≤ 10^6`
- `a_i ≠ 0`
- the functions in one test case are pairwise distinct
- the sum of `n^2` over all test cases does not exceed `3000^2`

## Input

The first line contains `t`.

Each test case starts with `n`. Then `n` lines follow, each with `a_i b_i c_i`.

## Output

For each test case print `n` integers `s_1 ... s_n`.

## Sample Input 1

```text
4
1 2 -1
-3 0 -3
-1 4 -5
1 2 -4
```

## Sample Output 1

```text
3 2 3 3
```

The functions are `x^2+2x-1`, `-3x^2-3`, `-x^2+4x-5`, and `x^2+2x-4`. The largest organized subsets are `{f1, f3, f4}` for `f1`, `f3`, and `f4`, and `{f1, f2}` for `f2`.

## Sample Input 2

```text
5
3 0 0
1 0 -5
-3 0 0
-1 0 10
1 0 -10
```

## Sample Output 2

```text
3 3 2 2 3
```

## Sample Input 3

```text
5
884 -667 497
680 -973 213
23 -548 -412
826 359 -333
773 212 218
```

## Sample Output 3

```text
3 3 3 1 2
```

## Solution

两式独立，当且仅当差

```text
D(x) = (a_i - a_j) x^2 + (b_i - b_j) x + (c_i - c_j)
```

对所有实数 `x` 都不为 0。

- `Δa ≠ 0`：这是二次式，判别式 `Δb² - 4·Δa·Δc < 0` 时没有实根。
- `Δa = 0` 且 `Δb ≠ 0`：这是一次式，必有一个实根，两式相交。
- `Δa = Δb = 0`：函数两两不同，所以差是非零常数，永不相交。这时判别式是 0，不能用来判断。

有组织的集合里每对都永不相交。永不相交时，必有一条整条在另一条下方。「严格在下方」可以传递：`f` 在 `g` 下、`g` 在 `h` 下，则 `f` 在 `h` 下。最大有组织子集就是这个偏序里的最长链。对每个 `f_i`，答案是经过它的最长链长度。

谁在下方是确定的：

- `a` 不同且两式不相交时，`a` 小的在无穷远处更低，所以整条都在下方。
- `a`、`b` 都相同，`c` 小的在下方。

按下标的 `a` 升序、再按 `c` 升序排列。每条「在下方」的边都从左指向右。`dp[i]` 是以 `i` 结尾、只用左边点的最长链；`fp[i]` 是从 `i` 出发、只用右边点的最长链。经过 `i` 的最长链是

```text
dp[i] + fp[i] - 1
```

左边接到 `i` 的点都在 `i` 下方，右边从 `i` 接出的点都在 `i` 上方。传递性保证左右拼起来仍然两两独立。答案按原下标写回。

### 样例 1

`f1 = x²+2x-1` 和 `f4 = x²+2x-4` 的 `a`、`b` 相同，差是常数 3，两式独立。再加 `f3 = -x²+4x-5`，三者两两独立，所以 `f1`、`f3`、`f4` 的答案是 3。`f2 = -3x²-3` 只能和其中一条放进同一条链，答案是 2。

### 排序

`dp` 只向左看，`fp` 只向右看。较低的抛物线在输入里可能排在后面。`x²`、`2x²+5`、`3x²+20` 严格嵌套，答案都是 3。若输入顺序是

```text
3 0 20
1 0 0
2 0 5
```

最高的 `3x²+20` 左边没有点，右边两条都在它下方，答案变成 1。按 `a` 排完它在最后，左边两条都能接上。

每组比较是 `O(n²)`。全部测试的 `n²` 之和不超过 `3000²`。
