The MST Company wants a cheapest network on n cities. City 1 is the capital. There are m possible bidirectional roads, the i-th joining a_i and b_i at cost w_i. The chosen roads must connect every city and must include exactly k roads incident to the capital.

Any optimal connected set is a tree, so it contains n − 1 roads. Print that count and the 1-based indices of the chosen roads, in any order. If no such tree exists, print -1.

## Input

The first line contains three integers n, m and k (1 ≤ n ≤ 5000, 0 ≤ m ≤ 10^5, 0 ≤ k < 5000) — the number of cities, the number of possible roads, and the required number of roads incident to the capital.

Each of the next m lines contains three integers a_i, b_i and w_i (1 ≤ a_i, b_i ≤ n, a_i ≠ b_i, 1 ≤ w_i ≤ 10^5), describing a road. Each unordered pair of cities appears at most once.

## Output

If a network exists, print n − 1, then the indices of the chosen roads. Otherwise print -1.

## Examples

**Input**

```
4 5 2
1 2 1
2 3 1
3 4 1
1 3 3
1 4 2
```

**Output**

```
3
1 5 2
```

**Input**

```
3 1 1
1 2 5
```

**Output**

```
-1
```

## 题解

与首都 1 相连的边叫做 special edge，其余叫做普通边。连通并且边数最少的子图是生成树，所以有解时答案恰有 n−1 条边，其中 special edge 恰好 k 条。n = 1 时只有 k = 0，答案是空树。k 不在 0 到 n−1 之间时无解。

### 惩罚以后，恰好 k 条就是原问题的最优

给所有 special edge 加上同一个整数惩罚 x，普通边的权值不动。一棵含 s 条 special edge 的生成树，修改权等于原权加上 x·s。

设 f(t) 为恰好 t 条 special edge 的生成树的最小原权；这样的树不存在时，f(t) 记为无穷大。

若 T 是修改图的一棵最小生成树，并且恰好有 k 条 special edge，则 T 就是原问题的最优解。另一棵恰好 k 条 special edge 的生成树 T' 满足

原权(T') + x·k ≥ 原权(T) + x·k，

两边的 x·k 相同，所以原权(T') ≥ 原权(T)。因此只要对某个 x 造出一棵修改图的最小生成树，并且 special edge 的条数恰好是 k。

### 可行条数是一段连续整数

引理：设 T、T' 都是生成树，并且 T' 的 special edge 更多。那么存在普通边 e ∈ T \\ T' 和 special edge f ∈ T' \\ T，使 T − e + f 与 T' − f + e 都仍然是生成树。

证明：取一条属于 T' 不属于 T 的 special edge f，加进 T。回路上必有一条属于 T 不属于 T' 的边 e。e 若是普通边，交换这两条边即可。e 若也是 special edge，则 T − e + f 的 special edge 条数不变，并且它和 T' 的对称差变小。这样换下去不能无限进行，否则 T 会变成 T'，条数却始终不变。

从 special edge 最少的生成树出发，每次换入一条、换出一条普通边，条数就增加 1。因此存在生成树的条数构成一段连续整数 [t_min, t_max]。

把引理用到 f(t−1) 和 f(t+1) 的各一棵最优树上。交换得到的两棵树都恰好有 t 条 special edge，原权之和仍是 f(t−1) + f(t+1)。两棵树的原权都至少是 f(t)，所以

2f(t) ≤ f(t−1) + f(t+1)。

f 在这段整数上是凸的，相邻差分随 t 增大。

### 同一个惩罚下，最小生成树的条数也是一段

令 g(t) = f(t) + x·t。g 仍是凸的，它的最小点构成一段整数 [L(x), R(x)]。这段恰好是修改图的最小生成树所能取到的 special edge 条数：条数落在外面的生成树，修改权严格更大。

L(x) 用 Kruskal 求得，平手时优先普通边，也就是代码里的 `strict = true`。边权是整数，这相当于只在修改权相等时避开 special edge。严格更轻的边无论是否 special，都会先被选中，所以得到的是一条修改权最小、并且 special edge 最少的生成树。

R(x) 是同一次 Kruskal 在平手时优先 special edge 的结果，条数最多。权值不同时，两种跑法都选更轻的那条；`strict` 只决定平手。

因此第一遍并不是把 special edge 全部留到最后。全部留到最后得到的是 t_min，它不随 x 变化。L(x) 用的是加过惩罚的权值，可能大于 t_min。

### 单调性与二分

x < y 时 L(x) ≥ L(y)，并且 R(x) ≥ R(y)。惩罚变大，special edge 变贵，最优树里它们不会变多。

先看 R。设 t = R(x)，任取 t' > t。t 在惩罚 x 下最优，故

f(t') − f(t) ≥ −x(t' − t)。

换成分更大的 y：

f(t') + y·t' − (f(t) + y·t) ≥ (y − x)(t' − t) > 0。

比 R(x) 更大的条数在惩罚 y 下严格更差，所以 R(y) ≤ R(x)。

再看 L。设 t = L(y)，任取 t' < t。t 在惩罚 y 下最优，故

f(t') − f(t) ≥ y(t − t')。

换成更小的 x：

f(t') + x·t' − (f(t) + x·t) ≥ (y − x)(t − t') > 0。

比 L(y) 更小的条数在惩罚 x 下已经严格更差，所以 L(x) ≥ L(y)。

「L(x) ≤ k ≤ R(x)」因此是 x 的一段区间，这段可以是空的。区间里的任何一个 x 都能用来构造。代码找到一个就返回，不必再收到端点。同一个 x 下，所有恰好 k 条 special edge 的修改图最小生成树有相同的修改权，k 又固定，所以原权都等于 f(k)。

二分的方向：

- L(mid) > k 时，更小的惩罚只会让 L 更大，答案在更大的惩罚那边。
- R(mid) < k 时，更大的惩罚只会让 R 更小，答案在更小的惩罚那边。
- L(mid) ≤ k ≤ R(mid) 时，这个 mid 可用。

图不连通时，两种 Kruskal 都得不到 n−1 条边，`searchPenalty` 直接失败。这里不需要事先再做一次连通性判断。

每个可行的 t 至少对应一个整数惩罚。对区间内部的 t，它是 g 的最小点，当且仅当

f(t) − f(t−1) ≤ −x ≤ f(t+1) − f(t)。

凸性使左右两段差分有大小关系，−x 有地方可放；差分是整数，所以 x 可以取整数。t_min 在惩罚足够大时最优，t_max 在惩罚足够小时最优。边权只有 1 到 10^5，这些惩罚都落在 ±10^5 内。代码搜索 [−200000, 200000]，覆盖整个范围。找不到这样的 x，就是没有恰好 k 条 special edge 的生成树。

### 用这个惩罚把树造出来

第一遍 `strict = true`，名额给到 n−1。它选出 L(x) 条 special edge。从这棵树出发，每次按引理换入一条 special edge、换出一条普通边，修改权不变，条数增加 1。换到 k 条时，那棵生成树仍是修改图的最小生成树，并且包含第一遍的全部 special edge。

第二遍只把这 L 条边并入并查集，名额改成 k − L。平手时，名额用完之前优先 special edge，用完之后优先普通边。先收缩已经属于某棵目标最小生成树的边，再按修改权做 Kruskal，得到的仍是包含这些边的最小生成树。

还要排除一种破坏最优性的情况：名额用完以后，丢掉一条严格更轻的 special edge，改选更重的普通边。这种边在第二遍里不会成为候选。

设 e 的修改权严格小于当前最轻的普通边，并且第二遍看到 e 时它的两端还不连通。先看第一遍那棵树 T 里所有修改权更小的边。按这些边加入 T 的顺序归纳：T 中更轻的 special edge 从第二遍一开始就收缩掉了；T 中更轻的普通边不受名额限制，第二遍轮到它时，两端若还没连通就会选上。因此第二遍处理 e 之前，T 用更轻的边连起来的点，第二遍也都已经连通。

于是 T 选到这个权值时，e 的两端同样不通。当时任何普通边都不比 e 更轻，第一遍会选 e。e 属于预设，第二遍在取候选之前就跳过它。

第二遍真正放弃的 special edge，修改权都大于或等于当时的普通边。名额用完之后只是在平手里改选普通边，修改权不变。名额没用完时，选择和「平手一律优先 special edge」的 Kruskal 相同。后者能取到 R(x) ≥ k 条，因此前者在生成树连好时已经恰好取满 k 条。最后条数不是 k，或者边数不是 n−1，就输出 −1。

### 实现

两类边分别按原权排序。同一个 x 加到所有 special edge 上，每一类内部的顺序不变，用两个指针按修改权合并即可。`room` 是这一遍还能再选的 special edge 条数；预设边已经并入并查集，不会再次输出。

### 样例

五条边是：

| 编号 | 边 | 原权 | special edge | 惩罚 −1 后 |
| --- | --- | --- | --- | --- |
| 1 | 1–2 | 1 | 是 | 0 |
| 2 | 2–3 | 1 | | 1 |
| 3 | 3–4 | 1 | | 1 |
| 4 | 1–3 | 3 | 是 | 2 |
| 5 | 1–4 | 2 | 是 | 1 |

x = −1 时，平手优先普通边：1–2 的修改权 0 小于普通边的 1，选 1–2；后面 1–4 和普通边都是 1，改选 2–3、3–4。树已经连通，L(−1) = 1，躲不开的只有边 1。平手优先 special edge 时会在 1–2 之后接上 1–4，再接 2–3，R(−1) = 2。1 ≤ 2 ≤ 2，这个惩罚可用。

第二遍预设边 1，名额还剩 1。1–4 与 2–3 修改权都是 1，名额还在，选 1–4；再用 2–3 连上 3。得到边 1、5、2，原权 1 + 2 + 1 = 4。修改权是 0 + 1 + 1 = 2，还原回去是 2 − (−1)·2 = 4。

x = 0 时两条跑法都只有 1 条 special edge，区间不含 2，二分会往更小的惩罚找。

第二个样例只有边 1–2，三次点连不成生成树，输出 −1。

### 复杂度

排序 O(m log m)。二分大约二十次，每次两遍并查集扫描，总时间 O(m log m)。n ≤ 5000，m ≤ 10^5。
