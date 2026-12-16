The restored submission log must be checked for chronological order. Each line is a pair `x k`: participant `k` sent a solution whose code had already appeared `x` times as distinct earlier solutions from that same participant. Identical resubmissions share the same `x`.

If a log entry has `x > 0`, some earlier entry for that participant must have `x - 1`.

## Input

The first line contains `n` (1 ≤ n ≤ 10^5), the number of submissions.

Each of the next `n` lines contains `x` and `k` (0 ≤ x ≤ 10^5, 1 ≤ k ≤ 10^5).

## Output

Print `YES` if the log can be chronological, otherwise `NO`.

## Examples

**Input**

```
2
0 1
1 1
```

**Output**

```
YES
```

**Input**

```
4
0 1
1 2
1 1
0 2
```

**Output**

```
NO
```

**Input**

```
4
0 1
1 1
0 1
0 2
```

**Output**

```
YES
```

## Note

In the first example, participant 1 sends a new solution and then the next distinct one.

In the second example, participant 2's first stored submission already has `x = 1`, with no earlier `x = 0`.

In the third example, participant 1 sends `x = 0`, then `x = 1`, then repeats `x = 0`. Participant 2 starts at `x = 0`.
