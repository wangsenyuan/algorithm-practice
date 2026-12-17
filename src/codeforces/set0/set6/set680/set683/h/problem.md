n pupils each have one best friend, and each pupil is exactly one person's best friend. Nobody is their own best friend. Each pupil starts with one book. Every day, every pupil gives the book they currently hold to their best friend.

a_i is the pupil whose best friend is i. After k days, report who holds the book that pupil i started with.

## Input

The first line contains n and k (2 ≤ n ≤ 10^5, 1 ≤ k ≤ 10^16). The second line contains n distinct integers a_1, a_2, ..., a_n (1 ≤ a_i ≤ n).

## Output

n distinct integers. The i-th is the pupil who has pupil i's original book after k days.

## Examples

### Example 1

**Input:**
```
4 1
2 4 1 3
```

**Output:**
```
3 1 4 2
```

Pupil 1's friend is 3, pupil 2's friend is 1, pupil 3's friend is 4, and pupil 4's friend is 2. After one day the books sit at 3, 1, 4, 2.

### Example 2

**Input:**
```
5 5
3 4 5 2 1
```

**Output:**
```
3 4 5 2 1
```

### Example 3

**Input:**
```
6 18
2 3 5 1 6 4
```

**Output:**
```
1 2 3 4 5 6
```

All six pupils lie on one cycle of length 6, and 18 is a multiple of 6, so every book is back with its owner.
