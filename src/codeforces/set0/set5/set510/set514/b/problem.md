Han Solo stands at (x0, y0) with a gun that destroys every stormtrooper on one line through that point. There are n stormtroopers at integer coordinates. None of them stands on the gun, though several may share a point. Find the minimum number of shots that destroys all of them.

## Input

The first line contains n, x0, y0 (1 ≤ n ≤ 1000, -10^4 ≤ x0, y0 ≤ 10^4).

Each of the next n lines contains xi, yi (-10^4 ≤ xi, yi ≤ 10^4).

## Output

Print one integer, the minimum number of shots.

## Examples

**Input**

```
4 0 0
1 1
2 2
2 0
-1 -1
```

**Output**

```
2
```

**Input**

```
2 1 2
1 1
1 0
```

**Output**

```
1
```

## Note

In the first example, (1, 1), (2, 2), and (-1, -1) lie on one line through the origin, and (2, 0) needs a second shot.

In the second example, both stormtroopers lie on the vertical line x = 1, which also passes through the gun.
