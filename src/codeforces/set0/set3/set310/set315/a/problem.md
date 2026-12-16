Sereja has n soda bottles and no opener. Bottle i is brand a_i, and it can open any other bottle of brand b_i. A bottle may be used while it is still closed, and one bottle may open several others. It does not open itself. Count the bottles that no bottle can open.

## Input

The first line contains n (1 ≤ n ≤ 100).

Each of the next n lines contains a_i and b_i (1 ≤ a_i, b_i ≤ 1000).

## Output

Print one integer, the number of bottles that stay closed.

## Examples

**Input**

```
4
1 1
2 2
3 3
4 4
```

**Output**

```
4
```

**Input**

```
4
1 2
2 3
3 4
4 1
```

**Output**

```
0
```

## Note

In the first example, each bottle opens only its own brand, and a bottle does not open itself, so all four stay closed.

In the second example, bottle 4 opens brand 1, bottle 1 opens brand 2, bottle 2 opens brand 3, and bottle 3 opens brand 4.
