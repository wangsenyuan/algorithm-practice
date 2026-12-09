# B. Secret String Patterns

[Problem link](https://codeforces.com/problemset/problem/2280/B)

**Contest:** [Codeforces Round 1133 (Div. 2)](https://codeforces.com/contest/2280)

time limit per test: 1 second

memory limit per test: 256 megabytes

input: standard input

output: standard output

**This is an interactive problem.**

## Problem

There is a secret binary string `s` of length `n`. Decide whether some index `i` (`1 ≤ i < n`) satisfies `s_i = 0` and `s_{i+1} = 1`.

A query is two integers `l` and `r` (`1 ≤ l ≤ r ≤ n`). The jury answers with the number of `1`s in `s_l … s_r`.

Use at most `5` queries.

## Constraints

- `1 ≤ t ≤ 10^3`
- `2 ≤ n ≤ 2·10^4`
- the hidden string does not change in response to queries

## Interaction

The first line contains `t`. Each test case then gives a single integer `n`.

- Query: `? l r`
- Answer: `! YES` if some adjacent pair is `01`, otherwise `! NO`

The answer line is not a query. Flush after every line. If a read returns `-1`, exit immediately.

## Sample interaction

```text
< 2
< 5
> ? 1 1
< 1
> ? 1 2
< 1
> ? 1 3
< 2
> ? 1 4
< 2
> ? 1 5
< 3
> ! YES
< 5
> ? 2 5
< 0
> ! NO
```

The first hidden string is `10101`, and `i = 2` works. After the second test's query, the only possible strings are `10000` and `00000`. Neither contains `01`.

## Solution

没有相邻 `01` 的二进制串只能是若干个 `1` 后面接若干个 `0`（两段都可以为空）。只要某个 `0` 出现在某个 `1` 前面，它们之间最近的一对一定贴在一起，否则中间那个字符会给出更近的一对。

先问 `? 1 n`，设 `1` 的个数是 `x`。

- `x = 0`：全是 `0`，答案是 `NO`。这时不能再问 `? 1 0`。
- 否则问 `? 1 x`。答案等于 `x` 时，前 `x` 位全是 `1`，剩下只能是 `0`，答案是 `NO`。
- 答案小于 `x` 时，前 `x` 位里有 `0`，于是某个 `1` 落在 `x` 之后，答案是 `YES`。

最多两次询问。
