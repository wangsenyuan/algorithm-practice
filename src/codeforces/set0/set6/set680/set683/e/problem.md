n athletes, numbered 1 through n, throw a hammer one by one. Athlete i remembers a_i: how many athletes with a larger identifier throw before i. Restore the order of identifiers. The inversion table determines one order.

## Input

The first line contains n (1 ≤ n ≤ 1000). The second line contains a_1, a_2, ..., a_n (0 ≤ a_i < n).

## Output

n distinct integers, the athletes in the order they throw.

## Examples

### Example 1

**Input:**
```
4
2 0 1 0
```

**Output:**
```
2 4 1 3
```

Before athlete 1 stand 2 and 4, both larger. Nobody larger stands before 2. Only 4 stands before 3. Nobody is larger than 4.

### Example 2

**Input:**
```
6
2 2 0 1 1 0
```

**Output:**
```
3 6 1 2 4 5
```
