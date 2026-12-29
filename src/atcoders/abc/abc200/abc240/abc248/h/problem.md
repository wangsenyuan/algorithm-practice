# H. Beautiful Subsequences

[Problem link](https://atcoder.jp/contests/abc248/tasks/abc248_h)

**Contest:** [UNIQUE VISION Programming Contest 2022 (AtCoder Beginner Contest 248)](https://atcoder.jp/contests/abc248)

time limit: 6 seconds

memory limit: 1024 MiB

score: 600 points

## Problem

You are given a permutation `P = (P_1, ..., P_N)` of `(1, ..., N)` and an integer `K`.

Count the pairs of integers `(L, R)` that satisfy both of these conditions:

- `1 ≤ L ≤ R ≤ N`
- `max(P_L, ..., P_R) - min(P_L, ..., P_R) ≤ R - L + K`

## Constraints

- `1 ≤ N ≤ 1.4·10^5`
- `P` is a permutation of `(1, ..., N)`
- `0 ≤ K ≤ 3`
- All values in the input are integers

## Input

```text
N K
P_1 P_2 ... P_N
```

## Output

Print the number of valid pairs.

## Sample Input 1

```text
4 1
1 4 2 3
```

## Sample Output 1

```text
9
```

The valid pairs are `(1,1)`, `(1,3)`, `(1,4)`, `(2,2)`, `(2,3)`, `(2,4)`, `(3,3)`, `(3,4)`, and `(4,4)`.

For `(L, R) = (1, 2)`, `max - min = 4 - 1 = 3` and `R - L + K = 2`, so the pair is not valid.

## Sample Input 2

```text
2 0
2 1
```

## Sample Output 2

```text
3
```

## Sample Input 3

```text
10 3
3 7 10 1 9 5 4 8 6 2
```

## Sample Output 3

```text
37
```

## Status

Solved. `solve` counts the valid pairs by sweeping the right endpoint and maintaining `max - min - (R - L)` on a segment tree.

## Solution

A length-1 interval is always valid: `max - min = 0` and `R - L + K = K ≥ 0`. There are `N` of those, and the rest of the work is counting the longer intervals.

### Rewrite the condition

`P` is a permutation, so the `R - L + 1` values in `P[L..R]` are distinct integers. They all lie between the minimum and the maximum, so

```text
max(P[L..R]) - min(P[L..R]) ≥ R - L
```

Define

```text
val(L, R) = max(P[L..R]) - min(P[L..R]) - (R - L)
```

Then `val(L, R) ≥ 0`, and the original condition

```text
max - min ≤ R - L + K
```

is exactly

```text
val(L, R) ≤ K
```

The answer is the number of pairs with `val(L, R) ≤ K`. The answer can be as large as `N(N+1)/2`, so it is stored in `int64`.

### Sweep the right endpoint

Scan `R` from left to right. After `R` is fixed, keep `val(L, R)` for every left endpoint `L ≤ R`, and add the number of those values that are at most `K`.

When `R` moves to the next position, three things happen to the old left endpoints `L < R`:

1. The length grows by 1, so every old `val(L, R-1)` decreases by 1.
2. If `P[R]` is larger than the previous maximum of `P[L..R-1]`, that maximum becomes `P[R]`, and `val` increases by the difference.
3. If `P[R]` is smaller than the previous minimum of `P[L..R-1]`, that minimum becomes `P[R]`, and `val` increases by the difference.

The new singleton `L = R` has `val(R, R) = 0`.

After the length decrease, a value may temporarily be `-1`. The maximum and minimum updates only increase `val`, and once they finish every value is again at least `0`. The count is taken after those updates.

### Monotonic stacks find the affected left endpoints

The left endpoints whose maximum changes form a contiguous range, and the same is true for the minimum. Two stacks locate those ranges.

The maximum stack stores indices in decreasing order of `P`. After processing `R - 1`, if the stack is `i1 < i2 < ... < it`, then

```text
P[i1] > P[i2] > ... > P[it]
```

and for a left endpoint in `(i_{j-1}, i_j]`, the maximum of `P[L..R-1]` is `P[i_j]`.

When `P[R]` arrives, pop every stack index whose value is smaller than `P[R]`. Suppose the popped index is `x`, and the index still below it is `prev` (or the range starts at the beginning if the stack is empty). For every `L` in `(prev, x]`, the old maximum was `P[x]` and the new maximum is `P[R]`, so add `P[R] - P[x]` to `val(L)`.

The minimum stack stores indices in increasing order of `P`. Pop every index whose value is larger than `P[R]`. For the same kind of range `(prev, x]`, the old minimum was `P[x]` and the new minimum is `P[R]`, so add `P[x] - P[R]` to `val(L)`.

Each index is pushed once and popped at most once, so the stacks contribute `O(N)` range updates over the whole scan.

### Segment tree of the `K + 1` smallest values

`K ≤ 3`, and after the updates every live value is at least `0`. To count how many left endpoints have `val ≤ K`, it is enough to know the `K + 1` smallest distinct values on a segment, together with how many times each of those values occurs. Any larger value is already greater than `K` and cannot contribute.

Each segment-tree node stores at most `K + 1` pairs `(value, count)`, sorted by value, plus a lazy range-add. Merging two nodes walks both sorted lists and keeps the smallest `K + 1` distinct values. When the next value equals the last kept value, its count is still added even if `K + 1` distinct values are already stored. Dropping that extra count would under-count a repeated value.

The operations are:

- range add, used for the length decrease and for the maximum and minimum updates
- point set, which writes `val(R, R) = 0` when the new right endpoint appears
- a query that merges the stored lists on `[1, R]` and sums the counts whose value is at most `K`

A range add shifts every stored value by the same amount, so the `K + 1` smallest values stay the `K + 1` smallest. A query only needs those lists, because the `K + 1` smallest values of a union come from the `K + 1` smallest values of the parts.

Unvisited positions stay at a large sentinel, so they never enter the count.

### Sample 1

```text
N = 4, K = 1
P = 1 4 2 3
```

Use 1-based positions. After each `R`, the live values are `val(L, R)` for `L = 1..R`.

- `R = 1`, `P = 1`. Values: `0`. One value is `≤ 1`. Answer `1`.
- `R = 2`, `P = 4`. The old value `0` becomes `-1` from the length increase. The maximum of `L = 1` changes from `1` to `4`, so that value becomes `2`. The new singleton is `0`. Values: `2, 0`. Only `L = 2` is `≤ 1`. Answer `2`. The rejected pair is `(1, 2)`, where `max - min = 3` and `R - L + K = 2`.
- `R = 3`, `P = 2`. Length decrease gives `1, -1`. The minimum of `L = 2` changes from `4` to `2`, so the second value becomes `1`. The new singleton is `0`. Values: `1, 1, 0`. All three are `≤ 1`. Answer `5`.
- `R = 4`, `P = 3`. Length decrease gives `0, 0, -1`. The maximum of `L = 3` changes from `2` to `3`, so the third value becomes `0`. The new singleton is `0`. Values: `0, 0, 0, 0`. All four are `≤ 1`. Answer `9`.

The nine pairs are `(1,1)`, `(1,3)`, `(1,4)`, `(2,2)`, `(2,3)`, `(2,4)`, `(3,3)`, `(3,4)`, and `(4,4)`.

### Complexity

There are `O(N)` stack pops. Each pop, each length decrease, and each point set is a segment-tree update that merges `O(K)` stored values, so one update costs `O(K log N)`. The query after each `R` has the same cost. With `N ≤ 1.4·10^5` and `K ≤ 3`, the total `O(N K log N)` work fits the time limit.
