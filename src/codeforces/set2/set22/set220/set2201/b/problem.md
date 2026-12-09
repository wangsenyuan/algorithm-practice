# B. Recollect Numbers

[Problem link](https://codeforces.com/problemset/problem/2201/B)

**Contest:** [Codeforces Round 1082 (Div. 1)](https://codeforces.com/contest/2201)

time limit per test: 2 seconds

memory limit per test: 256 megabytes

input: standard input

output: standard output

## Problem

There are `2n` cards, with each number `1, 2, ..., n` written on exactly two cards. They lie face down in a row. Each turn, flip exactly two cards. If they match, discard them. Otherwise, flip them face down again. The game ends when every card is discarded.

A fixed greedy strategy plays the row:

- If two cards that were flipped before and are still in play show the same number, flip that pair.
- Otherwise, flip the earliest card that has never been flipped. Call its number `x`. If some earlier flipped card still in play also shows `x`, flip that card second. Otherwise, flip the earliest card that has never been flipped, including the card just opened, as the second card.

"Earliest" means the leftmost card that satisfies the condition. This strategy is unique on every turn.

Given `n` and `k`, build an order of the `2n` cards on which this strategy wins in exactly `k` turns. If no such order exists, report that.

## Constraints

- `1 ≤ t ≤ 10^3`
- `1 ≤ n ≤ 300000`
- `1 ≤ k ≤ 1000000`
- the sum of `n` over all test cases does not exceed `300000`

## Input

The first line contains `t`.

Each test case is one line:

```text
n k
```

## Output

If an order exists, print `YES`, then `2n` integers `a_1 ... a_{2n}`. Each value from `1` to `n` appears exactly twice, and the greedy strategy takes exactly `k` turns. Any such order is accepted. `YES` is case-insensitive.

If no order exists, print `NO`.

## Sample Input 1

```text
2 3
```

## Sample Output 1

```text
YES
2 1 2 1
```

On `2 1 2 1` the turns are `(2, 1)`, then the two `2`s, then the two `1`s. That is `3` turns. Other orders with the same length are also accepted.

## Sample Input 2

```text
3 4
```

## Sample Output 2

```text
YES
1 3 2 2 1 3
```

## Sample Input 3

```text
3 2
```

## Sample Output 3

```text
NO
```

## Sample Input 4

```text
3 5
```

## Sample Output 4

```text
YES
1 2 3 1 2 3
```

## Sample Input 5

```text
6 10
```

## Sample Output 5

```text
YES
2 1 3 4 5 4 1 2 6 5 6 3
```

## Sample Input 6

```text
6 67
```

## Sample Output 6

```text
NO
```

## Solution

每回合最多拿走两张牌，`2n` 张牌至少要 `n` 回合。排成 `1 1 2 2 … n n` 时正好是 `n` 回合，每回合翻开一对。

一张牌如果第一次翻开就被拿走，只翻一次；先记住、以后再配对，就要翻两次。总翻牌次数是 `2k`。最后剩下的那一张一定会在第一次翻开时就和记忆里的另一张配上，所以不可能每张牌都翻两次，从而 `k ≤ 2n-1`。`n ≤ k ≤ 2n-1` 之外都是 `NO`。样例 `n=3, k=2` 和 `n=6, k=67` 都在这个范围外面。

这个区间里的每个整数都能排出来。令 `m = k-n+1`，则 `1 ≤ m ≤ n`。用 `1..m` 排一条链，花 `2m-1` 回合；`m+1..n` 各自排成 `x x`，每对 1 回合。总回合数是

```text
(2m-1) + (n-m) = n+m-1 = k
```

`m = 1` 时链就是 `1 1`，后面接 `2 2 … n n`。`m ≥ 2` 时链分三截：

```text
1 2 | 1 3 | 2 4 | 3 5 | … | (m-2) m | (m-1) m
开头   x=1   x=2   x=3         x=m-2    结尾
```

开头固定是 `1 2`。中间 `x` 从 `1` 到 `m-2`，每步接 `x, x+2`。最后接 `m-1, m`。`m = 5` 就是 `1 2 1 3 2 4 3 5 4 5`。

第一回合记住 `1` 和 `2`，下一张 `1` 马上配走。之后每引进一个新数字，都把它和记忆里的旧数字一起翻开。两个不同，旧数字在记忆里变成两张，下一回合专门清掉这两张，新数字留下。最后一个数字再花一回合配对。链结束时记忆是空的，后面的 `x x` 不会和它混在一起。

`n=6, k=10` 时 `m=5`，排列是 `1 2 1 3 2 4 3 5 4 5 6 6`。
