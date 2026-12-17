A periodic decimal between 0 and 1 is written as `0.non-periodic(period)`. The non-periodic part may be empty. The period is always present and may be 0. Together they contain at most 8 digits. Convert the number to an irreducible fraction p/q.

## Input

One string x, the periodic decimal (0 < x < 1).

## Output

p/q, where p and q are coprime positive integers.

## Examples

### Example 1

**Input:**
```
0.2(45)
```

**Output:**
```
27/110
```

0.2454545... = 2/10 + 45/(10·99) = 243/990 = 27/110.

### Example 2

**Input:**
```
0.75(0)
```

**Output:**
```
3/4
```

0.75000... = 75/100 = 3/4.
