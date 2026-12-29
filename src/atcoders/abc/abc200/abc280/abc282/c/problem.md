# C. String Delimiter

[Problem link](https://atcoder.jp/contests/abc282/tasks/abc282_c)

**Contest:** [HHKB Programming Contest 2022 Winter (AtCoder Beginner Contest 282)](https://atcoder.jp/contests/abc282)

time limit: 2 seconds

memory limit: 1024 MiB

## Problem

You are given a string `S` of length `N` consisting of lowercase English letters, `,`, and `"`. The number of `"` in `S` is even.

Let `2K` be the number of `"` in `S`. For each `i = 1, 2, ..., K`, the characters from the `(2i-1)`-th `"` through the `(2i)`-th `"` are enclosed.

Replace every `,` that is not an enclosed character with `.`, and print the resulting string.

## Constraints

- `1 ≤ N ≤ 2·10^5`
- `S` has length `N` and consists of lowercase English letters, `,`, and `"`
- `S` contains an even number of `"`

## Input

```text
N
S
```

## Output

Print the resulting string.

## Sample Input 1

```text
8
"a,b"c,d
```

## Sample Output 1

```text
"a,b"c.d
```

`"a,b"` is enclosed, and `c,d` is not. The only comma outside the enclosed characters is the seventh character, so it becomes `.`.

## Sample Input 2

```text
5
,,,,,
```

## Sample Output 2

```text
.....
```

## Sample Input 3

```text
20
a,"t,"c,"o,"d,"e,"r,
```

## Sample Output 3

```text
a."t,"c."o,"d."e,"r.
```

## Status

I/O and the official samples are in place. `solve` is left as a TODO.
