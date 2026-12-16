Arrange 4^n integers into a 2^n by 2^n matrix so its beauty is maximum. The beauty of a matrix is its maximum element m, plus, unless the matrix is 1 by 1, the beauties of the four 2^{n-1} by 2^{n-1} blocks it splits into. A 1 by 1 matrix is worth its only element.

## Input

The first line contains an integer 4^n (1 ≤ 4^n ≤ 2·10^6), the number of values.

The second line contains 4^n integers a_i (1 ≤ a_i ≤ 10^9).

## Output

Print one integer, the maximum beauty.

## Examples

**Input**

```
1
13
```

**Output**

```
13
```

**Input**

```
4
1 2 3 4
```

**Output**

```
14
```

## Note

One maximum arrangement of the second sample is

```
1 2
3 4
```

Its beauty is the matrix maximum 4, plus the four cells 1, 2, 3, and 4, which totals 14.
