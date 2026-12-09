# A. Win or Freeze

Source: <https://codeforces.com/problemset/problem/150/A>

Starting from `q`, players take turns replacing the current number with a
non-trivial divisor. The player unable to move wins. Determine the winner under
optimal play and, if the first player wins, provide a winning first move (or
zero if no move is possible).

## Proof

Count prime factors with multiplicity; for example, `12 = 2 * 2 * 3` has
three. A position is winning if the player whose turn it is can force a win.

- If `q = 1` or `q` is prime, there is no non-trivial divisor. The current
  player wins immediately, so the required first move is `0`.
- If `q` has exactly two prime factors, every non-trivial divisor is prime.
  Every move therefore leaves the opponent with no move, so the current player
  loses.
- If `q` has at least three prime factors, take any two of them and write
  their product. It is a non-trivial divisor of `q` and has exactly two prime
  factors. As shown above, that leaves a losing position for the opponent, so
  the current player wins.

These cases cover every input and justify both the winner and the constructed
first move. Trial division takes `O(sqrt(q))` time and stores `O(log q)` prime
factors.
