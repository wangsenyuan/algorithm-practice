# C. Tree Diameter

[Problem link](https://codeforces.com/contest/1146/problem/C)

**Contest:** [Forethought Future Cup - Elimination Round](https://codeforces.com/contest/1146)

time limit per test: 4 seconds

memory limit per test: 256 megabytes

input: standard input

output: standard output

**This is an interactive problem.**

## Problem

There is a hidden tree on `n` nodes. Edge weights are positive integers at most `100`. The distance between two nodes is the sum of the weights on the unique path.

A query gives two nonempty disjoint sets. The jury returns the maximum distance between a node in the first set and a node in the second set.

Find the diameter, the maximum distance between any pair of nodes, using at most `9` queries.

## Constraints

- `1 ≤ t ≤ 1000`
- `2 ≤ n ≤ 100`
- each edge weight is from `1` to `100`

## Interaction

The first line contains `t`. Each test case then gives a single integer `n`.

- Query: `k1 k2 a1 ... ak1 b1 ... bk2`
- The two sets are nonempty, disjoint, and together contain at most `n` nodes
- Answer: `-1 d`, where `d` is the diameter

The answer line is not a query. Flush after every line. If a read returns `-1`, exit immediately.

## Sample 1

One tree consistent with the statement note is

```text
3-1 (1), 1-2 (3), 2-4 (5), 4-5 (1)
```

`dist(1, 5) = 9` and the diameter is `dist(3, 5) = 10`.

## Sample 2

One edge joins nodes `1` and `2` with weight `99`. The diameter is `99`.

## Solution

任意一个点的最远点都是某条直径的端点。先问 `{1}` 到 `{2..n}` 的最大距离，再把候选点二分，直到只剩那个端点。最后问这个端点到其余所有点的最大距离，就是直径。`n ≤ 100` 时二分加上两次全量询问不超过 `9` 次。

另一个做法是按编号的二进制位把点分成两组。直径两端的编号至少有一位不同，那一次询问会返回直径，其余询问不会更大。
