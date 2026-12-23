# B. Race Against Time

[Problem link](https://codeforces.com/problemset/problem/868/B)

**Contest:** [Codeforces Round 438 by Sberbank and Barcelona Bootcamp (Div. 1 + Div. 2 combined)](https://codeforces.com/contest/868)

time limit per test: 2 seconds

memory limit per test: 256 megabytes

input: standard input

output: standard output

## Problem

The universe is a clock face with hour, minute, and second hands. Time is frozen at `h` hours, `m` minutes, and `s` seconds.

Misha stands on the number `t1`. He must reach the number `t2`. He may walk either way around the face. The hands are barriers: he cannot step over a hand or walk around its tip. He can move from `t1` to `t2` only along an arc that contains no hand.

The positions of `t1` and `t2` do not coincide with any hand.

## Constraints

- `1 ≤ h ≤ 12`
- `0 ≤ m, s ≤ 59`
- `1 ≤ t1, t2 ≤ 12`
- `t1 ≠ t2`

## Input

One line with five integers `h`, `m`, `s`, `t1`, and `t2`.

## Output

Print `YES` if Misha can move from `t1` to `t2`, and `NO` otherwise. The answer is case-insensitive.

## Sample Input 1

```text
12 30 45 3 11
```

## Sample Output 1

```text
NO
```

## Sample Input 2

```text
12 0 1 12 1
```

## Sample Output 2

```text
YES
```

## Sample Input 3

```text
3 47 0 4 9
```

## Sample Output 3

```text
YES
```

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
