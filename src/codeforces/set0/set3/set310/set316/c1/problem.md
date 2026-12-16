The dressing room is an n by m grid, and n·m is even. Each cell holds one shoe. Every id from 1 to n·m/2 appears in exactly two cells. A pair lies together when those two cells share a side, so their Manhattan distance is 1. Find the minimum number of shoes that must move to make every pair lie together.

This is the easy version: 2 ≤ n, m ≤ 8.

## Input

The first line contains n and m.

Each of the next n lines contains m integers, the shoe ids in that row.

## Output

Print one integer, the minimum number of shoes that change cells.

## Examples

**Input**

```
2 3
1 1 2
2 3 3
```

**Output**

```
2
```

**Input**

```
3 4
1 3 2 6
2 1 5 6
4 4 5 3
```

**Output**

```
4
```

## Note

In the first example, pair 1 already shares a side, and so does pair 3. The two shoes numbered 2 are not adjacent.

## Discussion

A final arrangement partitions the grid into adjacent pairs of cells. For a
fixed partition, assign cost 0 to a pair whose original shoe IDs match, and
cost 1 otherwise. Its minimum number of moved shoes is exactly the sum of
these costs.

For the lower bound, every unequal pair must lose at least one of its two
original shoes. To attain it, regard each unequal cell pair `(x, y)` as an
edge between shoe IDs `x` and `y`. Every ID appears twice in the grid. IDs
in equal pairs are already complete; every other ID therefore has degree two
in this graph. Its edges decompose into cycles, including two-edge cycles.
Orient each cycle consistently. For each cell pair, keep the shoe at the
tail and replace the other with its mate. Each ID is kept once and moved once,
so all pairs are completed with exactly one move per unequal cell pair.

Color the grid like a chessboard. Every adjacent pair joins opposite colors,
and a partition into adjacent pairs is a perfect bipartite matching. Connect
the source to black cells and white cells to the sink, with capacity 1 and
cost 0. Connect each black cell to its adjacent white cells with capacity 1
and the cost defined above. A minimum-cost flow of `n*m/2` units gives the
minimum number of moved shoes. A perfect matching exists because one grid
dimension is even, allowing a row-wise or column-wise pairing.

For C1, at most 64 cells are present. The implementation uses successive
shortest augmenting paths with SPFA; its standard worst-case bound is
`O(F * V * E)`, with `F = n*m/2` and `V, E = O(n*m)`. Space is `O(n*m)`.
