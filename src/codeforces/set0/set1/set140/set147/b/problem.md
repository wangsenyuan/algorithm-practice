# B. Smile House

[Problem link](https://codeforces.com/problemset/problem/147/B)

**Contest:** [Codeforces Testing Round 4](https://codeforces.com/contest/147)

time limit per test: 3 seconds

memory limit per test: 256 megabytes

input: standard input

output: standard output

## Problem

A smile house has `n` rooms and `m` doors. A door between rooms `i` and `j` adds `c_ij` to Petya's mood when he walks from `i` to `j`, and `c_ji` when he walks from `j` to `i`.

A cycle is a sequence of rooms `a_1, a_2, ..., a_k` where each consecutive pair is connected by a door and `a_k` is connected back to `a_1`. Rooms in the sequence may repeat, so the cycle need not be simple. Its length is `k`. The shortest possible length is `2`.

Find the shortest cycle whose edge weights sum to a positive number. Walking around that cycle raises the mood without bound. If no such cycle exists, print `0`.

## Constraints

- `1 ≤ n ≤ 300`
- `0 ≤ m ≤ n(n - 1) / 2`
- `1 ≤ i, j ≤ n`, `i ≠ j`
- `-10^4 ≤ c_ij, c_ji ≤ 10^4`
- each pair of rooms has at most one door
- no door connects a room to itself

## Input

```text
n m
i_1 j_1 c_ij c_ji
...
i_m j_m c_ij c_ji
```

## Output

Print the minimum length of a cycle with positive total weight, or `0`.

## Sample Input 1

```text
4 4
1 2 -10 3
1 3 1 -10
2 4 -10 -1
3 4 0 -3
```

## Sample Output 1

```text
4
```

The walk `1 → 3 → 4 → 2 → 1` has weights `1 + 0 + (-1) + 3 = 3` and visits `4` rooms.

## Solution

要找权值和为正、经过房间数最少的回路。房间可以重复，所以答案按序列长度算，最短可以是 `2`。

最短的那条不会在中间重复房间。若某个房间在中途出现两次，整段走法就拆成两段更短的回路，权值和为正，至少有一段也是正的。因此答案只可能是 `2` 到 `n`，或者 `0`。

「恰好 `k` 条边」本身不能二分。两条正边组成的 `2` 回路绕两圈是 `4` 步，中间的 `3` 步可能根本走不回去。给每个房间加一条权值 `0` 的自环之后，少走的步可以用停留补上，权值和不变。于是「恰好 `k` 步回到起点且权值和大于 `0`」等价于存在长度不超过 `k` 的正权回路。这个性质随 `k` 变大保持成立，可以二分。单独停在自环上的权值是 `0`，不会被当成正权回路，所以答案不会变成 `1`。

用 `(max, +)` 矩阵表示最大权。`f[p][i][j]` 是从 `i` 到 `j` 恰好走 `2^p` 步的最大权，没有路就是负无穷。`f[0]` 是原图加上这些自环：

```text
f[p + 1] = f[p] × f[p]
C[i][j] = max_t (A[i][t] + B[t][j])
```

三个房间的边是 `1→2` 权值 `4`，`2→1` 权值 `-1`，`2→3` 权值 `5`，`3→1` 权值 `-2`。`f[0]` 为

```text
      1    2    3
1     0    4   -∞
2    -1    0    5
3    -2   -∞    0
```

`f[1]` 是恰好 `2` 步。`2 → 1` 这一格的三条中转是

```text
t = 1:  2→1 再停在 1，  -1 + 0 = -1
t = 2:  停在 2 再走 2→1， 0 + (-1) = -1
t = 3:  2→3→1，           5 + (-2) = 3
```

所以这一格是 `3`。整张 `f[1]` 是

```text
     1   2   3
1    3   4   9
2    3   3   5
3   -2   2   0
```

对角线 `f[1][1][1] = 3` 来自 `1→2→1`。它大于 `0`，说明长度为 `2` 的正权回路已经存在。

从高位到低位拼最小长度。当前已经有一段恰好 `len` 步的最大权。若再接上 `2^p` 步后，仍没有房间能以正权回到自己，就把这一位带上，`len` 增加 `2^p`。否则最小长度不超过 `len + 2^p`，这一位先不带。扫完后 `len` 是最大的仍然不行的长度，答案是 `len + 1`。如果连 `n` 都不行，答案是 `0`。

样例里长度为 `2` 的四扇门权值和都是负的。`1 → 3 → 4 → 2 → 1` 的权值是 `1 + 0 + (-1) + 3 = 3`，长度 `4`，这就是最短的正权回路。

每次矩阵乘法是 `O(n^3)`，倍增和拼长度各 `O(log n)` 次。总时间 `O(n^3 log n)`。`n ≤ 300` 时可以在 `3` 秒内完成。
