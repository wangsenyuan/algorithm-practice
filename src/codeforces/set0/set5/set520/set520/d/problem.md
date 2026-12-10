Vasya and Petya built a figure from m cubes. The cubes are numbered 0, 1, ..., m − 1, each number used once. Cube i stands with its lower left corner at integer coordinates (x_i, y_i). The ground is the line y = 0, and y grows upwards.

The figure is stable. A cube at (x, y) is stable when y = 0, or when at least one cube stands at (x − 1, y − 1), (x, y − 1), or (x + 1, y − 1), so the two cubes touch by a side or a corner.

The boys take the figure apart. In one move a cube is removed and placed to the right of the cubes already removed. After every removal the remaining figure must stay stable. The numbers of the removed cubes, from first to last, are the digits of a base-m integer. The first removed cube is the most significant digit. Leading zeros are allowed.

Vasya wants this number to be as large as possible. Petya wants it as small as possible. Vasya moves first. Both play optimally. Print the number they form, modulo 10^9 + 9.

## Input

The first line contains an integer m (2 ≤ m ≤ 10^5).

Each of the next m lines contains two integers x_i and y_i (−10^9 ≤ x_i ≤ 10^9, 0 ≤ y_i ≤ 10^9), the coordinates of the cube numbered i. The lines are in increasing order of the numbers. The original figure is stable, and no two cubes share a cell.

## Output

Print the resulting number modulo 10^9 + 9.

## Examples

**Input**

```
3
2 1
1 0
0 1
```

**Output**

```
19
```

**Input**

```
5
0 0
0 1
0 2
0 3
0 4
```

**Output**

```
2930
```

## 题解

拆下的编号从左到右是一个 m 进制数，先拆的是最高位。还剩 k+1 块时，这一位选 d，后面无论怎么拆，总数都落在 d·m^k 和 d·m^k + (m^k − 1) 之间。选 d−1 最多只能到 d·m^k − 1。所以 Vasya 每步在当前能拆的积木里拿最大编号，Petya 拿最小编号。后面的依赖变化补不回这一位的差距。取模只在最后输出时做。

一块积木可拆，当且仅当每块还压在它上面的积木都不只靠它。正上方指高一层、横坐标相差不超过 1 的位置。给每块记 `cnt`，表示脚下还在的支撑数。可拆就是它上方每一块还在的积木都有 `cnt ≥ 2`；上面没有积木时直接可拆。

拆掉 `x` 只改邻居：

- 压在 `x` 上的积木，`cnt` 减 1。减到 1 时，剩下的那块唯一支撑从可拆集合里拿走。
- 托着 `x` 的积木重新检查。`x` 不再压着它们，不再被唯一依赖的可以拆。

连续的柱子或左右错开的阶梯都是同一条链，一次只松开下面那一层。稳定图形里，高度为 y 的积木下面至少还有 y 块，所以 y < m，可以按高度分层。每一层按 x 排序后，用滑动窗口找出横坐标落在 [x−1, x+1] 里的支撑。

可拆编号放进线段树，树根上同时有最小值和最大值。一共 m 步，每步 O(log m)，邻接关系每个立方最多三条，总时间 O(m log m)。

第一个样例里，2 和 0 都靠 1，一开始只能拆 2 和 0。Vasya 拿 2，1 仍是 0 的唯一支撑，Petya 拿 0，最后 Vasya 拿 1。三进制 201 等于 19。第二样例是一根柱子，只能自上而下拆成 43210，五进制值是 2930。
