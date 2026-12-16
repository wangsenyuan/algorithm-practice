The robot starts at an unknown point (X, Y) on an infinite plane. It is given n distinct anchor points. In one move it goes up, down, left, or right by a chosen distance k (0 ≤ k ≤ 10^9). The jury answers with the minimum Manhattan distance from the robot's new position to any anchor. Find the original (X, Y) in at most 10 moves. Printing the answer is not a move.

A query is `? U k`, `? D k`, `? L k`, or `? R k`. The answer line is `! X Y`. After each query, print a newline and flush. If the response is -1, exit immediately.

## Input

The first line contains t (1 ≤ t ≤ 100). Each test case starts with n (1 ≤ n ≤ 100), then n lines of anchor coordinates x_i y_i. All coordinates, including the hidden start, lie between -10^9 and 10^9. The start does not change between moves.

## Output

For each test case, the moves and one answer line.

## Example

Two cases. The hidden starts are (100, 99) and (-1, 0).

```
? D 99
100
? L 101
1
! 100 99
? L 0
1
? U 1
2
? R 2
0
! -1 0
```

The first anchor list is just (0, 0). The second is (1, 1), (2, 2), (3, 3), (-1, -1).


## ideas
1. 假设使用两次机会移动到top-right, 这时候的w = x_top - x1 + y_top - y1
2. x_top + y_top - (x1 + y1)
3. 按照 (x + y) 考虑. 可以知道 x0 + 1e9 + y0 + 1e9 = max(x + y) + w
4. 同样的可以找到最小的(x + y), x0 - 1e9 + y0 - 1e9 = min(x + y) + v (无效)
5. 按照(y - x) 最大,  y0 + 1e9 - y1 + x1 - (x0 - 1e9) = v
6. y0 + 1e9 - x0 + 1e9 - (y1 - x1) = v
