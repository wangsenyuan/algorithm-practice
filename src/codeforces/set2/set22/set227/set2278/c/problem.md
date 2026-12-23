# C. Math and Physics

[Problem link](https://codeforces.com/problemset/problem/2278/C)

**Contest:** [Codeforces Round 1131 (Div. 3)](https://codeforces.com/contest/2278)

time limit per test: 2 seconds

memory limit per test: 256 megabytes

input: standard input

output: standard output

## Problem

There are `n` nuclear cores in a line, numbered from `1` to `n` from left to right. The `i`-th core has initial mass `a_i`.

In one operation, choose a core `i` (`1 ≤ i ≤ k`, where `k` is the current number of cores) whose mass `a_i ≥ 2`. Split it into two positive integers `x` and `y` with `x ≥ 1`, `y ≥ 1`, and `x + y = a_i`.

The chosen core is then removed, so the number of cores decreases by `1`. Mass `x` is added to the left neighbor if it exists, and mass `y` is added to the right neighbor if it exists. A missing neighbor means that part of the mass is lost to the environment.

The sequence shifts to close the gap. The process stops when no further operation is possible.

Determine whether the process can end with exactly one core. If it can, find the maximum possible mass of that final core.

## Constraints

- `1 ≤ t ≤ 10^4`
- `2 ≤ n ≤ 2 · 10^5`
- `1 ≤ a_i ≤ 1000`
- The sum of `n` over all test cases does not exceed `2 · 10^5`

## Input

The first line contains `t`, the number of test cases.

Each test case is two lines:

```text
n
a_1 a_2 ... a_n
```

## Output

For each test case, print the maximum possible mass of the final remaining core. If it is impossible to end with exactly one core, print `-1`.

## Sample Input 1

```text
4
1 2 3 4
```

## Sample Output 1

```text
9
```

One optimal sequence:

- Split `2` into `1` and `1`. The sequence becomes `[2, 4, 4]`.
- Split the first `4` into `1` and `3`. The sequence becomes `[3, 7]`.
- Split `3` into `1` and `2`. The `1` is lost on the left, and the `2` is added to the remaining core. The final sequence is `[9]`.

## Sample Input 2

```text
5
1 1 1 1 1
```

## Sample Output 2

```text
-1
```

No core has mass at least `2`, so no operation can be performed.

## Sample Input 3

```text
2
6 7
```

## Sample Output 3

```text
12
```

## Solution

Splitting an interior core sends both parts to its two neighbors, so the total mass stays the same. Splitting an endpoint loses the part that has no neighbor, and that lost part is at least `1`.

The process can finish with one core only when some operation is possible. If every mass is `1`, the answer is `-1`.

Otherwise at least one core can be split. Reducing the line to one core always ends by merging the last two cores, and that merge loses at least `1`. The final mass is therefore at most `sum(a) - 1`.

That bound is reachable when some interior core has mass at least `2`. Split that core into two positive parts. Both neighbors receive at least `1`, and every core already has mass at least `1`, so both neighbors then have mass at least `2`. The same split can continue on interior cores until two cores remain, with no mass lost along the way. The last merge loses exactly `1` by sending `1` off the end. The answer is `sum(a) - 1`.

When every interior core has mass `1`, the first split has to use an endpoint. Split that endpoint into `1` and `a_i - 1`, and lose the `1`. The neighboring interior `1` becomes `a_i`, which is at least `2`, and it is now an endpoint of the shorter line. Repeating this roll removes each of the `n - 2` interior cores and loses `1` each time. The final merge loses one more. The total loss is `n - 1`, and the answer is `sum(a) - (n - 1)`, which is also `a_1 + a_n - 1`. For `n = 2` there is no interior core, so this case applies and the answer is `a_1 + a_2 - 1`.

On `[1, 2, 3, 4]`, the interior cores `2` and `3` can be split, the sum is `10`, and the answer is `9`. On `[1, 1, 2]`, the only interior core is `1`, the sum is `4`, and the answer is `4 - 2 = 2`. On `[2, 1, 2]`, both endpoints are heavy and the interior is still `1`, so the answer is `5 - 2 = 3`. The scan is `O(n)`.
