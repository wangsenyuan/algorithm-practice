# C. Powers Of Two

[Problem link](https://codeforces.com/problemset/problem/1095/C)

## Problem

You are given two integers `n` and `k`. Represent `n` as the sum of exactly
`k` powers of two, where each power can be used more than once.

If such a representation exists, print `YES` and any valid list of powers.
Otherwise, print `NO`.

## Constraints

- `1 <= n <= 10^9`
- `1 <= k <= 10^5`

## Input

The only line contains `n` and `k`.

## Output

Print `NO` if no representation exists. Otherwise, print `YES`, followed by
exactly `k` powers of two whose sum is `n`.

## Sample

```text
Input
9 4

Output
YES
1 2 2 4
```

## Solution

Write `n` in binary. Each set bit represents one power of two, so the number
of set bits is the minimum number of powers needed to sum to `n`. If this
count is greater than `k`, a representation with exactly `k` terms is
impossible.

Store how many copies of each power `2^d` are currently in the representation.
Initially, this is just the binary representation of `n`. Replacing one
`2^d` with two copies of `2^(d-1)` preserves the sum and increases the number
of terms by exactly one.

The solution splits available powers from largest to smallest. At each
exponent, it splits as many copies as needed, up to the number of terms still
missing. Newly created smaller powers can be split at the next exponent. If
the desired count still cannot be reached after considering every exponent,
there is no valid representation.

Otherwise, expand the counts into a list of powers and return it.

## Complexity

- Time: `O(log n + k)`
- Space: `O(log n + k)`
