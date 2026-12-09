# D. Divisibility Game

[Problem link](https://codeforces.com/problemset/problem/2203/D)

**Contest:** [Educational Codeforces Round 187 (Rated for Div. 2)](https://codeforces.com/contest/2203)

time limit per test: 2 seconds

memory limit per test: 512 megabytes

input: standard input

output: standard output

## Problem

Alice and Bob play a game with an array `a` of `n` elements and an array `b` of `m` elements. Alice moves first. A move chooses `x` from `a` and `y` from `b`:

- Alice must choose them so that `x` divides `y`
- Bob must choose them so that `x` does not divide `y`

Then one occurrence of `y` is removed from `b`. `x` stays in `a`. The player who cannot move loses.

Print the winner when both play optimally.

## Constraints

- `1 ≤ t ≤ 10^4`
- `1 ≤ n, m ≤ 10^6`
- `1 ≤ a_i, b_i ≤ n + m`
- the sum of `n` over all test cases does not exceed `10^6`
- the sum of `m` over all test cases does not exceed `10^6`

## Input

The first line contains `t`.

Each test case is three lines:

```text
n m
a_1 a_2 ... a_n
b_1 b_2 ... b_m
```

## Output

For each test case print `Alice` or `Bob`.

## Sample Input 1

```text
9 3
3 2 4 2 2 4 4 2 4
6 7 12
```

## Sample Output 1

```text
Alice
```

One optimal line is `(x, y) = (3, 6)`, then Bob must take `7` because every `x` divides `12`, then Alice takes `12` and `b` is empty.

## Sample Input 2

```text
10 3
3 2 5 4 2 5 3 4 4 4
10 7 13
```

## Sample Output 2

```text
Bob
```

## Sample Input 3

```text
1 5
1
1 2 3 4 5
```

## Sample Output 3

```text
Alice
```

## Solution

`x` 选完还留在 `a` 里，所以某个 `y` 能被多少个 `a` 中的元素整除，从开局到它被删掉都不变。删掉一个 `y` 也不改变其他 `y` 的这个计数。记这个计数为 `div[y]`，`b` 里的每个数属于且只属于一类：

- `div[y] = n`：每个 `x` 都整除它，只有 Alice 能拿。记 `A` 个。
- `div[y] = 0`：没有 `x` 整除它，只有 Bob 能拿。记 `B` 个。
- `0 < div[y] < n`：两边都能拿。记 `p` 个。

不存在谁都拿不了的数：`div[y] = n` 和 `div[y] = 0` 不能同时成立。

`a = [2]`、`b = [4, 8]` 时，两个数都是 `div[y] = n = 1`，所以 `A = 2`、`B = 0`、`p = 0`。Alice 连拿两个，Bob 没有合法步。

### 先拿公共数

公共的 `p` 个数，两边都该优先拿。谁先去拿自己的私有数，就等于把一个公共数让给对方：自己的可走步数少 1，对方多 1。

Alice 先手，公共数她拿 `⌈p/2⌉` 个，Bob 拿 `⌊p/2⌋` 个。之后只剩私有数，轮到谁就只能拿自己的。两边能走的总步数是

```text
Alice: ⌈p/2⌉ + A
Bob:   ⌊p/2⌋ + B
```

Alice 先手，步数必须严格更多才赢，相等时轮到她却无子可走：

```text
⌈p/2⌉ + A > ⌊p/2⌋ + B
A + (p mod 2) > B
```

### 样例 1

`a` 里只有 `2、3、4`。

- `6` 能被 `2、3` 整除，不能被 `4` 整除，是公共数。
- `7` 三个都不整除，只有 Bob 能拿。
- `12` 三个都整除，只有 Alice 能拿。

`A = 1`，`B = 1`，`p = 1`。`1 + 1 > 1`，Alice 赢。对应的走法是 Alice 拿 `6`，Bob 只能拿 `7`（每个 `x` 都整除 `12`），Alice 再拿 `12`。

样例 2 里 `10` 是公共数，`7` 和 `13` 都只有 Bob 能拿：`A = 0`，`B = 2`，`p = 1`，`1 > 2` 不成立，Bob 赢。样例 3 的 `a = [1]`，`1` 整除每个 `b`，所以 `A = 5`，`B = 0`，`p = 0`，Alice 赢。

### 计算 div

`a` 里的重复值要分别计数。先记 `cnt[v]` 为 `v` 在 `a` 中的出现次数，再把每个出现过的值加到它的所有倍数上：

```text
for i = 1 .. n+m:
    if cnt[i] = 0: continue
    for j = i, 2i, 3i, ... ≤ n+m:
        div[j] += cnt[i]
```

然后按上面的三类扫一遍 `b`。单组上界 `n+m ≤ 2·10⁶`，倍数循环大约是 `2·10⁶ · ln(10⁶) ≈ 3·10⁷` 次加法。全部测试的 `n`、`m` 之和各自不超过 `10⁶`。
