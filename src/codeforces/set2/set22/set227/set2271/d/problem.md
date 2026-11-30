# D. Target Infection

[Problem link](https://codeforces.com/problemset/problem/2271/D)

time limit per test: 2 seconds

memory limit per test: 256 megabytes

## Problem

You are given `n` pairwise disjoint infection intervals `[l_i, r_i]` on the
number line. Every integer position inside an interval is infected; all other
positions are not infected.

There are `m` people standing consecutively at positions
`s, s+1, ..., s+m-1`. Let `f(s)` be the number of people standing at infected
positions. Given `k`, find any integer `s` such that `f(s) = k`, or report
that no such `s` exists.

## Constraints

- `1 <= t <= 10^4`
- `1 <= n <= 2 * 10^5`
- `1 <= m <= 10^9`
- `0 <= k <= m`
- `1 <= l_i <= r_i <= 10^15`
- `r_i + 1 < l_(i+1)` for every `i < n`
- The sum of `n` over all test cases does not exceed `2 * 10^5`

## Input

The first line contains `t`, the number of test cases.

Each test case starts with `n`, `m`, and `k`. Each of the next `n` lines
contains the endpoints `l_i` and `r_i` of an infection interval. The intervals
are given from left to right.

## Output

For each test case, print `-1` if no valid `s` exists. Otherwise print any
valid starting position `s` with `1 <= s <= 10^18`.

## Solution

Let `I(p)` be `1` when position `p` is infected and `0` otherwise. A group
starting at `s` occupies the inclusive interval `[s, s+m-1]`; let `f(s)` be
the number of infected positions in that interval.

Instead of recomputing `f(s)` for every possible start, compare consecutive
starts. Moving the group one position right removes `s` and adds `s+m`, so

```text
f(s+1) - f(s) = I(s+m) - I(s).
```

The right-hand side changes only when either `s` or `s+m` crosses an endpoint
of an infection interval. Since interval membership changes at `l_i` and
`r_i+1`, the relevant start boundaries are

```text
l_i, r_i+1, l_i-m, r_i+1-m.
```

Keep only boundaries between `1` and `maxR+1`, where `maxR` is the last
interval's right endpoint. Add `1` and `maxR+1`, sort them, and remove
duplicates. For each adjacent pair `p < q`, the difference
`delta = I(p+m) - I(p)` is constant for all integer starts
`s` in `[p, q-1]`. Thus, if `f(p)` is known,

```text
f(s) = f(p) + (s-p) * delta.
```

Check this range for a start whose count is `k`:

- If `delta == 0`, every start in the range has count `f(p)`.
- If `delta == 1`, the only possible offset is `k-f(p)`.
- If `delta == -1`, the only possible offset is `f(p)-k`.

For a nonzero `delta`, accept the candidate only when its offset is in
`[0, q-p-1]`. Then advance the count to the next boundary with
`f(q) = f(p) + (q-p)*delta`.

The initial value `f(1)` is the total length of intersections between the
infection intervals and `[1,m]`. Because all intervals are sorted and
disjoint, `I(p)` can be found with binary search for the first interval whose
right endpoint is at least `p`, followed by checking its left endpoint.

For `k == 0`, `maxR+1` is immediately a valid start. For `k > 0`, no start
greater than `maxR` can include an infected position, so scanning through the
sentinel boundary `maxR+1` covers every possible answer. If no segment
contains a valid start, output `-1`.

Sorting and deduplicating `O(n)` boundaries takes `O(n log n)`. Each boundary
uses two binary searches among the intervals to compute `delta`, also
`O(n log n)` total. Overall complexity is `O(n log n)` per test case, with
`O(n)` additional space.

## Sample

```text
Input
6
1 5 5
7 11
2 4 3
1 2
5 6
3 5 4
1 3
5 6
8 8
1 3 2
10 12
3 6 0
1 1
4 5
10 12
1 1000000000 1
1000000000000000 1000000000000000

Output
7
-1
2
9
42
999999876543210
```
