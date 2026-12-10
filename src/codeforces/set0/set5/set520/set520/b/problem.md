Vasya has found a strange device. On the front panel there are a red button, a blue button, and a display showing a positive integer. The red button multiplies the displayed number by two. The blue button subtracts one. If the number stops being positive, the device breaks. The display can show arbitrarily large numbers. Initially it shows n.

Bob wants the display to show m. Find the minimum number of button presses.

## Input

The only line contains two distinct integers n and m (1 ≤ n, m ≤ 10^4).

## Output

Print one integer, the minimum number of presses.

## Examples

**Input**

```
4 6
```

**Output**

```
2
```

**Input**

```
10 1
```

**Output**

```
9
```

## Note

In the first example, press blue once (4 becomes 3), then red once (3 becomes 6).

In the second example, doubling is unnecessary. Press blue nine times.
