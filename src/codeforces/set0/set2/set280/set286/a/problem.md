A permutation p of size n uses each integer from 1 to n once. It is lucky when p[p[i]] = n - i + 1 for every i from 1 to n (indices are 1-based). Given n, find any lucky permutation, or report that none exists.

## Input

One integer n (1 ≤ n ≤ 10^5).

## Output

Print -1 if no lucky permutation exists. Otherwise print n distinct integers p1, p2, ..., pn.

## Examples

### Example 1

**Input:**
```
1
```

**Output:**
```
1
```

### Example 2

**Input:**
```
2
```

**Output:**
```
-1
```

### Example 3

**Input:**
```
4
```

**Output:**
```
2 4 1 3
```

### Example 4

**Input:**
```
5
```

**Output:**
```
2 5 3 1 4
```


## ideas
1. 假设 n = 2
2. P[P[i]] = n - i + 1
3. 如果 P = [1, 2]
4. P[1] = 1, P[P[1]] = 2 - 1 + 1 = 2, 不成立
5. P = [2, 1],
6. P[P[1]] = P[2] = 1 != 2 - 1 + 1 = 2 无解
7. 假设P[1] = x
8. P[P[1]] = P[x] = n - 1 + 1 = n, P[x] = n
9. P[P[x]] = P[n] = n - x + 1
10. P[2] = y
11. P[y] = P[P[2]] = n - 2 + 1
12. P[n-1] = P[n-2+1] = P[P[y]] = n - y + 1
13. 1, x, n 是一组
14. 2, y, n - 1 是一组?  

'''
2 4 1 3 

P[1] = 2, P[2] = n, P[n] = n - 2 + 1 = 3
P[3] = P[P[n]] = 1

'''

P[1] = x, P[x] = P[P[1]] = n, P[n] = P[P[x]] = n - x + 1
P[P[n]] = 1
P[P[n-1]] = n - (n - 1) + 1 = 2
.
P[P[1]] = n

P[w] = P[P[?] = w] = n - ? + 1
