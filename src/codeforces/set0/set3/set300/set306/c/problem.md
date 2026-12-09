# C. White, Black and White Again

[Problem link](https://codeforces.com/problemset/problem/306/C)

**Contest:** [Codeforces Round 186 (Div. 2)](https://codeforces.com/contest/306)

time limit per test: 3 seconds

memory limit per test: 256 megabytes

## Problem

Over the next `n` days, there will be `w` distinct good events and `b` distinct
not-so-good events. At least one event happens each day, and events on a day
must all be of the same type.

Count the ways to distribute the events, in order, over the days so that the
days consist of three non-empty consecutive stripes: a white stripe of good
events, a black stripe of not-so-good events, then another white stripe of
good events. Every day belongs to exactly one stripe. Events of the same type
are distinct, and their order within each day matters.

Print the answer modulo `1000000009`.

## Constraints

- `3 <= n <= 4000`
- `2 <= w <= 4000`
- `1 <= b <= 4000`
- `w + b >= n`

## Input

The only line contains three integers `n`, `w`, and `b`.

## Output

Print the number of valid configurations modulo `1000000009`.

## Samples

### Sample 1

```text
Input
3 2 1

Output
2
```

### Sample 2

```text
Input
4 2 2

Output
4
```

### Sample 3

```text
Input
3 2 2

Output
4
```

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
