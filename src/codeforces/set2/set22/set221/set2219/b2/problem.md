There is a secret array a of length 2n+1. Its values are integers from 1 to n. Every value appears twice, except one value that appears three times.

Find the three positions of the value that appears three times. Ask at most 33 queries. A query is

? k s1 s2 ... sk

with k distinct indices from 1 to 2n+1. The response is how many distinct values among the chosen positions appear exactly once in that selection. The array does not change. If a query is invalid or the limit is exceeded, the response is -1; exit immediately.

When the positions x, y, z are known, print

! x y z

in any order. That line is not a query. Then handle the next test case.

## Input

The first line contains t (1 ≤ t ≤ 500). Each test case starts with n (2 ≤ n ≤ 1000). The sum of n over test cases does not exceed 2·10^4.

## Output

For each test case, the queries and one answer line, as above.

## Example

The secret array is [1, 1, 1, 2, 2].

```
? 2 1 2
0
? 2 1 4
2
? 2 1 5
2
? 5 1 2 3 4 5
0
? 4 1 2 3 4
1
! 1 2 3
```
