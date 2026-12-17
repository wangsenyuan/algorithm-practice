The recent-actions list has n distinct threads. After a refresh, the thread now in position i used to be in position a_i. A new message moves its thread to the top. No new threads appeared. Count the threads that must have a new message: a thread counts only when every sequence of updates that produces this order also updates that thread.

## Input

The first line contains n (1 ≤ n ≤ 10^5). The second line contains n distinct integers a_1, a_2, ..., a_n (1 ≤ a_i ≤ n), the old position of the thread now at place i.

## Output

One integer, the number of threads that surely have a new message.

## Examples

### Example 1

**Input:**
```
5
5 2 1 3 4
```

**Output:**
```
2
```

Threads 2 and 5 stand before thread 1, so both have a new message. Threads 1, 3, and 4 can stay unchanged if only 2 and 5 were updated.

### Example 2

**Input:**
```
3
1 2 3
```

**Output:**
```
0
```

The order is unchanged, so there may be no new messages.

### Example 3

**Input:**
```
4
4 3 2 1
```

**Output:**
```
3
```

Only thread 1 can contain no new message.

## Solution

A new message moves its thread to the front. Threads that stay unchanged keep their old relative order, and they occupy a suffix of the new list. Their old positions form a strictly increasing suffix of `a`.

Every valid unchanged set is a suffix of the longest strictly increasing suffix. A thread surely has a new message when it lies outside that suffix. The answer is `n` minus the length of that suffix.

For `3 5 1 2 4`, the suffix `1 2 4` is increasing, and `5` is greater than `1`, so the suffix stops there. The two threads in front must move. Updating 5 and then 3 produces the list:

```
1 2 3 4 5
→ 5 1 2 3 4
→ 3 5 1 2 4
```

The scan counts that suffix from the right. `expect` starts at `n`. When position `i` holds `expect`, that thread can stay, and the next expected old index is one smaller. When `expect` instead sits at index `j`, every old index at or left of `j` belongs to the moved prefix. Those values are discarded, and the stable region starts at `j + 1`. The result is `n` minus the number of kept positions.

On the same example, `5` sits at index 1, so it is discarded and the frontier moves to 2. Then `4`, `2`, and `1` are kept. Three threads stay, and the answer is 2. The pass is `O(n)`.
