# E. Deleting Numbers

This is an interactive problem.

There is an unknown integer `x` (`1 ≤ x ≤ n`). Find `x`.

The set starts as `{1, 2, ..., n}`. You may perform at most `10000` operations of these types:

- `A a`: how many multiples of `a` are still in the set. `1 ≤ a ≤ n`.
- `B a`: the same count, then delete every multiple of `a`. `x` is never deleted. `2 ≤ a ≤ n`.
- `C a`: declare `x = a`. This operation is allowed once, and the program must terminate immediately. `1 ≤ a ≤ n`.

The count of operations includes `A`, `B`, and `C`.

## Input

The first line contains one integer `n` (`1 ≤ n ≤ 10^5`). Later replies arrive during the interaction.

## Interaction

Each query is one line: an uppercase letter `A`, `B`, or `C`, and an integer `a`.

After `A` or `B`, read one integer, the answer to that query. After `C`, terminate.

Print a newline after every query and flush the output. Do not print the extra blank lines shown in the sample.

## Hacks

One line with two integers `n` and `x` (`1 ≤ x ≤ n ≤ 10^5`).

## Example

`n = 10`, `x = 4`.

```
B 4
2
A 2
4
A 8
0
C 4
```

Initially the set is `{1,2,3,4,5,6,7,8,9,10}`. `B 4` sees `{4,8}` and deletes `8`, leaving `{1,2,3,4,5,6,7,9,10}`. `A 2` sees `{2,4,6,10}`. `A 8` sees no remaining multiple of `8`. `C 4` is correct.

## Solution

`n = 1` has only `x = 1`. For larger `n`, split the primes into those at most `√n` and those above `√n`. A number `≤ n` has at most one prime factor above `√n`.

After `B p`, every multiple of `p` except `x` is gone. A later `A p^k` then returns `1` exactly when `p^k` divides `x`, and `0` otherwise. For each prime `p ≤ √n`, delete its multiples and scan powers from the highest `p^k ≤ n` down to `p`. The first power that still returns `1` is the exact power of `p` in `x`. Multiply those powers into `y`. Then `x = y` or `x = y · p` for one prime `p > √n`.

If `y > 1`, every small prime factor of `x` is already known. For each large prime `p` with `y · p ≤ n`, ask `A (y · p)`. The multiples of a small prime were already deleted, so `y · p` is still in the set only when it equals `x`. A reply of `1` means `x = y · p`. If every such query returns `0`, then `x = y`.

If `y = 1`, then `x` is `1` or one large prime. After the small-prime deletions, the set is `{1}` together with the large primes. `B` of a large prime `p` removes `p` when `x ≠ p`, and keeps it when `x = p`. Asking `A p` after every large `B p` would exceed the operation limit, so the large primes are processed in increasing blocks of `100`. Delete every prime in the block, then ask `A 1`. Each deleted prime drops the set size by `1`, unless that prime is `x`. A drop equal to the block length means `x` is outside the block. A drop one smaller means `x` is one of those primes: ask `A p` for each prime in the block, and the reply `1` identifies `x`. If every block drops by its full length, `x = 1`.

The primes are taken in increasing order, so a composite multiple of a large prime has already been removed by a smaller prime factor. At `n = 10^5` there are 65 primes up to `√n` and 9527 larger primes. The small-prime phase uses a few hundred operations, and blocks of `100` keep the worst case under `10000`, including the final `C x`. Blocks of `50` can exceed the limit when `x` is `1` or a late large prime.
