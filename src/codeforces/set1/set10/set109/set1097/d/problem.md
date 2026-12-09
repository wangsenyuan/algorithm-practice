# D. Makoto and a Blackboard

[Problem link](https://codeforces.com/problemset/problem/1097/D)

## Problem

You are given integers `n` and `k`. Initially, a blackboard contains `n`.
Perform `k` operations. In each operation, choose uniformly at random one of
the positive divisors of the current number and replace the number on the
blackboard with that divisor.

Find the expected value of the number remaining after all operations, modulo
`10^9 + 7`.

## Constraints

- `1 <= n <= 10^15`
- `1 <= k <= 10^5`

## Input

The only line contains `n` and `k`.

## Output

Print the expected value modulo `10^9 + 7`.

## Sample

```text
Input
6 1

Output
3
```

## Solution

Factor `n` into primes:

```text
n = p1^e1 * p2^e2 * ... * pm^em
```

A divisor of the current number is formed by choosing an exponent independently
for each prime. If the current exponent of `p` is `y`, its new exponent is
uniformly chosen from `0` through `y`. Therefore, the exponent processes for
different primes are independent.

### Probability DP for one prime

For a fixed prime `p` with maximum exponent `e`, let `dp[x]` be the probability
that its current exponent is `x`. Initially, the exponent is `e` with
probability 1.

After one operation, the probability of getting exponent `x` is the sum of
contributions from every old exponent `y >= x`:

```text
next[x] = sum(dp[y] / (y + 1)) for y from x to e
```

Division is performed using modular inverses modulo `10^9 + 7`.

Computing every sum independently would take `O(e^2)` per operation. The sums
are suffix sums, so calculate them in one backward pass:

```text
suffix = 0
for x from e down to 0:
    suffix += dp[x] / (x + 1)
    next[x] = suffix
```

Repeat this transition `k` times. The resulting distribution depends on `e`
and `k`, but not on the prime `p`, so the implementation computes it only once
for each distinct exponent.

### Combining the primes

For prime `p`, the expected value of its contribution is:

```text
E_p = sum(dp[x] * p^x) for x from 0 to e
```

Because the prime exponent processes are independent, the expected final
number is the product of these values:

```text
answer = E_p1 * E_p2 * ... * E_pm modulo 10^9 + 7
```

### Complexity

Trial division takes `O(sqrt(n))` time. For each distinct prime exponent `e`,
the DP takes `O(k * (e + 1))` time and `O(e + 1)` space. The distribution is
reused for primes that have the same exponent.
