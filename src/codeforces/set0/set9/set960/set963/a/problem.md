# A. Alternating Sum

[Problem link](https://codeforces.com/problemset/problem/963/A)

**Contest:** [Tinkoff Internship Warmup Round 2018 and Codeforces Round 475 (Div. 1)](https://codeforces.com/contest/963)

time limit per test: 1 second

memory limit per test: 256 megabytes

input: standard input

output: standard output

## Problem

You are given integers `a` and `b`, and a sequence `s_0, s_1, ..., s_n` where every term is `1` or `-1`. The sequence is `k`-periodic and `k` divides `n + 1`: for every `i` with `k ≤ i ≤ n`, `s_i = s_{i-k}`.

Print the non-negative remainder of

```text
Σ s_i * a^(n-i) * b^i    (i from 0 to n)
```

modulo `10^9 + 9`. The modulus is `10^9 + 9`, not the usual `10^9 + 7`.

## Constraints

- `1 ≤ n ≤ 10^9`
- `1 ≤ a, b ≤ 10^9`
- `1 ≤ k ≤ 10^5`
- `k` divides `n + 1`

## Input

```text
n a b k
s
```

`s` has length `k` and contains only `+` and `-`. The `i`-th character (0-based) is `+` when `s_i = 1`, and `-` when `s_i = -1`. Only the first `k` terms are given.

## Output

Print one integer, the sum modulo `10^9 + 9`.

## Sample Input 1

```text
2 2 3 3
+-+
```

## Sample Output 1

```text
7
```

`2^2 * 3^0 - 2^1 * 3^1 + 2^0 * 3^2 = 7`.

## Sample Input 2

```text
4 1 5 1
-
```

## Sample Output 2

```text
999999228
```

The sum is `-1^4 * 5^0 - 1^3 * 5^1 - 1^2 * 5^2 - 1^1 * 5^3 - 1^0 * 5^4 = -781`, and `-781 ≡ 999999228 (mod 10^9+9)`.

## Solution

`n` 到 `10^9`，不能逐项累加。`k` 整除 `n+1`，令 `m = (n+1)/k`。下标写成 `i = tk + r`，`r` 从 `0` 到 `k-1`，`t` 从 `0` 到 `m-1`。周期给出 `s_{tk+r} = s_r`，第 `i` 项是

```text
s_r · a^{n-tk-r} · b^{tk+r}
= s_r · a^{n-r} · b^r · (b · a^{-1})^{tk}
= s_r · a^{n-r} · b^r · q^t
```

其中 `q = (b · a^{-1})^k`。对 `r` 和 `t` 分开求和，第一段

```text
Z = Σ_{r=0}^{k-1} s_r · a^{n-r} · b^r
```

与 `t` 无关，可以提出来：

```text
Σ_{i=0}^{n} s_i a^{n-i} b^i = Z · (1 + q + … + q^{m-1})
```

`Z` 只有 `k` 项。从 `a^n` 开始，每往后一项乘 `b · a^{-1}`，再乘上 `s_r`。模数 `10^9+9` 是质数，`1 ≤ a < 10^9+9`，所以 `a` 的逆元一定存在。

等比和分两种：

```text
q ≡ 1：和是 m，答案是 Z·m
q ≢ 1：和是 (q^m - 1) · (q - 1)^{-1}，答案是 Z 乘这个和
```

`q ≡ 1` 只说明 `(b · a^{-1})^k ≡ 1`。`a = b` 时确实如此；`k` 是偶数且 `b ≡ -a` 时，`(-1)^k = 1`，同样 `q ≡ 1`，但 `a` 和 `b` 不相等。这时直接套 `(q^m - 1) / (q - 1)` 会除以 `0`。

样例 1 的 `m = 1`，等比和是 `1`，答案就是 `Z = 4 - 6 + 9 = 7`。样例 2 的 `k = 1`，`Z = -1`，`q = 5`，`m = 5`，答案是 `-(5^5 - 1) / 4 = -781`，模 `10^9+9` 得到 `999999228`。
