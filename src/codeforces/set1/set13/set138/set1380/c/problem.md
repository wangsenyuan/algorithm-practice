# C. Create the Teams

[Problem link](https://codeforces.com/problemset/problem/1380/C)

## Problem

There are `n` students, and student `i` has skill level `a_i`. Each student can
belong to at most one team. A team's strength is the minimum skill level among
its members multiplied by the number of members in that team.

Find the maximum number of teams whose strength is at least `x`.

## Constraints

- `1 <= t <= 2 * 10^5`
- `1 <= n <= 2 * 10^5`
- `1 <= x, a_i <= 10^9`
- The sum of `n` over all test cases does not exceed `2 * 10^5`.

## Input

The first line contains `t`, the number of test cases. Each test case consists
of two integers `n` and `x`, followed by `n` integers describing the students'
skill levels.

## Output

For each test case, print the maximum number of teams.

## Sample

```text
Input
5
5 10
7 1 4 5 3
4 4
1 1 1 1
6 10
5 4 3 2 1 1
4 5
5 3 2 1
5 3
1 1 1 1 1

Output
2
1
1
1
1
```

## Status

The I/O and sample tests are in place. `solve` is left as a TODO.
