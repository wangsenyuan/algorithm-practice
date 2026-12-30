# 算法学习索引

这份文档按算法特点整理仓库里已经有文字说明的题解，方便学习和查阅。每个条目写一句核心做法，并链接到对应的题解目录。

## 收录范围

- 条目来自 [学习时间线](timeline/README.md) 和带有 `## Solution`、`## Discussion` 等小节的 `problem.md`。
- 仓库共有 5500 多个题解，大多数只有代码，没有收录在这里。完整列表见 [题解索引](index/README.md)。
- 一道题只放在一个主要分类下。同一题如果在时间线里出现过两次，这里只保留一条。
- 只搭好 I/O、`solve` 仍是 TODO 的题目不收录。

## 目录

- [前缀和、差分与扫描](#前缀和差分与扫描)
- [双指针与滑动窗口](#双指针与滑动窗口)
- [单调栈与单调队列](#单调栈与单调队列)
- [二分答案与三分搜索](#二分答案与三分搜索)
- [贪心、排序与构造](#贪心排序与构造)
- [动态规划](#动态规划)
- [线段树、树状数组与分块](#线段树树状数组与分块)
- [分治与 CDQ](#分治与-cdq)
- [图论](#图论)
- [数论与组合计数](#数论与组合计数)
- [位运算与异或](#位运算与异或)
- [博弈](#博弈)
- [几何](#几何)
- [交互题](#交互题)
- [字符串与模拟](#字符串与模拟)

## 前缀和、差分与扫描

- [Codeforces 2239B](../src/codeforces/set2/set22/set223/set2239/b/)：圆桌上的快乐值展开后没有交叉项，每个座位可以独立决定是否拿礼物，邻居和用倍增前缀和计算。
- [Codeforces 180C](../src/codeforces/set0/set1/set180/set180/c/)：一次切分得到大写前缀和小写后缀，代价是左边的小写字母数加右边的大写字母数，用两个计数扫描。
- [Codeforces 632B](../src/codeforces/set0/set6/set630/set632/b/)：Bob 翻转一个前缀或一个后缀，前缀和加一次从右向左的扫描就能算出每个切点。
- [Codeforces 2151C](../src/codeforces/set2/set21/set215/set2151/c/)：最长停留时间是占用最密的合法区域面积，`k` 与 `k-2` 的答案之间只差一段前缀和。
- [Codeforces 2276C](../src/codeforces/set2/set22/set227/set2276/c/)：子数组和能被 `k` 整除，当且仅当两端前缀余数相同，用余数频次表统计。
- [Codeforces 2276E](../src/codeforces/set2/set22/set227/set2276/e/)：每个起点的坏结尾构成一段区间，差分数组把这些区间变成每个位置被覆盖的次数。
- [Codeforces 79B](../src/codeforces/set0/set0/set070/set079/b/)：把荒地和询问按行优先顺序一起扫，格子的作物由它前面的荒地数决定。
- [Codeforces 2244E](../src/codeforces/set2/set22/set224/set2244/e/)：对两种交替目标串，一次区间翻转修复一段不匹配，前缀统计每段不匹配的起点。
- [Nowcoder 56446C](../src/nowcoder/contest/p56446/c/)：每次更新是一段斜率为 `+1` 再变为 `-1` 的折线，常数项和斜率分别做差分，最后一次前缀扫描还原数组。
- [Codeforces 2241D](../src/codeforces/set2/set22/set224/set2241/d/)：从右向左扫描，把每个位置多出来的量向左推一格，最后第 0 位没有剩余就成功。
- [Codeforces 2271D](../src/codeforces/set2/set22/set227/set2271/d/)：窗口滑动时感染数的变化在相邻感染点之间是常数，每段是等差数列，目标值落在其中一步。
- [Codeforces 2259G](../src/codeforces/set2/set22/set225/set2259/g/)：把 `a[i] - i·k` 变成非增序列后，删除一个位置会让后面的元素落到一条阶梯上，用单调指针累加超出阶梯的部分。

## 双指针与滑动窗口

- [Codeforces 279B](../src/codeforces/set0/set2/set270/set279/b/)：右端点在下一本书还能放下时前进，放不下就丢掉左边一本，两个端点都只向前走。
- [Codeforces 253B](../src/codeforces/set0/set2/set250/set253/b/)：排序后用双指针找最长窗口，使最大值不超过最小值的两倍。
- [Codeforces 2245B](../src/codeforces/set2/set22/set224/set2245/b/)：排序后，小于 `c` 的左端值和当前最大的右端值配对。
- [Codeforces 2223B](../src/codeforces/set2/set22/set222/set2223/b/)：把比值约分后排序，用双指针统计有多少对满足大小关系。
- [Luogu P3069](../src/luogu/set3/p3069/)：窗口最多容纳 `k+1` 个品种，滑动窗口并维护右端品种在窗口内的出现次数。
- [Codeforces 2252B](../src/codeforces/set2/set22/set225/set2252/b/)：分别匹配 `01…` 和 `10…`，保留剩余 0、1 个数相差不超过 1 的最长前缀。

## 单调栈与单调队列

- [Codeforces 212D](../src/codeforces/set0/set2/set210/set212/d/)：不对称的单调栈边界把每个子数组最小值归给一个下标，每个下标的贡献是关于窗口长度的梯形。
- [Codeforces 2205D](../src/codeforces/set2/set22/set220/set2205/d/)：保留下来的排列先降后升，对选定的谷底，递减栈统计左右两侧还能留下的前缀最大值。
- [AtCoder AALC001 O](../src/atcoders/contest/aalc001/o/)：单调栈标出以每个下标为最左最小值的子数组矩形，查询把矩形拆成关于端点的多项式。
- [AtCoder ABC248 H](../src/atcoders/abc/abc200/abc240/abc248/h/)：右端点右移时，单调栈找出最大值或最小值发生变化的左端点区间，线段树只保留最小的 `K+1` 个值。

## 二分答案与三分搜索

- [Codeforces 1090L](../src/codeforces/set1/set10/set109/set1090/l/)：对候选人数 `w`，每节课能容纳 `min(容量, w)`，这个判定单调，可以二分最大人数。
- [Codeforces 2229D](../src/codeforces/set2/set22/set222/set2229/d/)：二分答案后，每列变成达到阈值的个数，再判断合并后阈值能否一直保留。
- [Codeforces 2226C](../src/codeforces/set2/set22/set222/set2226/c/)：二分最大的 MEX，贪心地把大于 `2r` 的空闲值分给缺失的余数 `r`。
- [AtCoder ABC250 D](../src/atcoders/abc/abc200/abc250/abc250/d/)：质数 `q` 只枚举到立方根，再二分有多少个更小的质数 `p` 满足 `p·q³ ≤ N`。
- [Codeforces 335A](../src/codeforces/set0/set3/set330/set335/a/)：二分纸张数，每个字母需要的格子数是出现次数除以纸张数再向上取整。
- [Codeforces 2128E1](../src/codeforces/set2/set21/set212/set2128/e1/)：把不小于 `v` 的数标成 `+1`、其余标成 `-1`，长度至少为 `k` 且和非负的子数组说明中位数至少是 `v`。
- [Codeforces 2128E2](../src/codeforces/set2/set21/set212/set2128/e2/)：能出现的中位数构成闭区间，先求出上下界，再滑动见证区间，为区间内每个整数记录一段。
- [Gym 105161E](../src/gym/set105161/e/)：并行二分，树状数组记录从 `high` 到 `mid` 需要的额外减半次数，付得起这个代价的询问才走向左边。
- [Luogu P3250](../src/luogu/set3/p3250/)：二分重要度，路径在欧拉序上打标记，子树覆盖数小于存活路径数的服务器仍有可避开的请求。
- [Luogu P3332](../src/luogu/set3/p3332/)：从大的一侧二分，线段树对不小于中点的插入做区间加，已经看到 `k` 个这样的值就留在较大的一半。
- [Luogu P3834](../src/luogu/set3/p3834/)：离线按值分治，树状数组统计较小一半落在询问区间里的个数。
- [Luogu P2617](../src/luogu/set2/p2617/)：整体二分，插入和删除是树状数组上的 `+1` 和 `-1`。
- [Codeforces 289B](../src/codeforces/set0/set2/set280/set289/b/)：所有格子模 `d` 的余数必须相同，同一余数类上的代价是凸的，用三分搜索再检查最后几个候选。
- [AtCoder ABC426 E](../src/atcoders/abc/abc400/abc420/abc426/e/)：相对距离在两人都在走时是凸的，先到者停下后又是凸的，在较早的到达时刻切开后分别做三分搜索。

## 贪心、排序与构造

- [Codeforces 41B](../src/codeforces/set0/set0/set040/set041/b/)：记录目前见过的最低买入价，当天卖出即可。
- [Codeforces 261A](../src/codeforces/set0/set2/set260/set261/a/)：只有最小的购物车容量有用，先付最贵的那些，再免费拿走接下来两件。
- [Codeforces 472C](../src/codeforces/set0/set4/set470/set472/c/)：每个人的两种写法从较小的开始试，选第一个仍严格大于前一个名字的写法。
- [Codeforces 479B](../src/codeforces/set0/set4/set470/set479/b/)：每次从最高的塔搬一块到最矮的塔，直到等高或次数用完。
- [Codeforces 479C](../src/codeforces/set0/set4/set470/set479/c/)：按计划日期排序，提前日仍不早于空闲日就选提前日，否则选计划日。
- [Codeforces 489C](../src/codeforces/set0/set4/set480/set489/c/)：最小数用最小的合法首位并把剩余和数放到末尾，最大数从左填 9。
- [Codeforces 492C](../src/codeforces/set0/set4/set490/set492/c/)：先提高最便宜的论文，每门课停在满分。
- [Codeforces 710B](../src/codeforces/set0/set7/set710/set710/b/)：数轴上距离和在中位数处最小，偶数个点时取靠左的中位数。
- [Codeforces 1196B](../src/codeforces/set1/set11/set119/set1196/b/)：段和为奇数当且仅当段内奇数个数为奇数，切点落在前 `k-1` 个奇数之后。
- [Codeforces 1197C](../src/codeforces/set1/set11/set119/set1197/c/)：一段的代价是整个区间，每多切一刀就去掉一个相邻间隔，所以去掉最大的 `k-1` 个间隔。
- [Codeforces 1201C](../src/codeforces/set1/set12/set120/set1201/c/)：只有较大的一半能抬高中位数，排序后看这一半的前缀能抬多高。
- [Codeforces 1211C](../src/codeforces/set1/set12/set121/set1211/c/)：每天先满足最低份数，还缺的份数从当天上限内最便宜的剩余量里取。
- [Codeforces 1380C](../src/codeforces/set1/set13/set138/set1380/c/)：技能从大到小排序，队伍人数乘最弱成员达到 `x` 时队伍成立。
- [Codeforces 1579D](../src/codeforces/set1/set15/set157/set1579/d/)：总是让剩余次数最多的两个人见面，第二名降到第三人的次数时停下并把两人放回堆。
- [Codeforces 2038A](../src/codeforces/set2/set20/set203/set2038/a/)：总上限不够就全做 0，否则从左到右只做后面的人做不完的那部分。
- [Codeforces 2161C](../src/codeforces/set2/set21/set216/set2161/c/)：价格都不超过 `X`，能让累计和绕回时买最大的，否则买最小的。
- [Codeforces 2200D](../src/codeforces/set2/set22/set220/set2200/d/)：把门之间的开区间旋转到最小值在最前，再插到外面第一个更大的值之前。
- [Codeforces 2209D](../src/codeforces/set2/set22/set220/set2209/d/)：下一种颜色不能和前一个、也不能和往前三个相同，在合法颜色里取剩余最多的。
- [Codeforces 2248B](../src/codeforces/set2/set22/set224/set2248/b/)：两个数组一起排序，每个目标前后都要有尚未使用的源值。
- [Codeforces 2254E](../src/codeforces/set2/set22/set225/set2254/e/)：数组是 `b` 的某个排列的前缀和，每次取仍能让前缀至少为 1 的最小剩余值。
- [Codeforces 2252C](../src/codeforces/set2/set22/set225/set2252/c/)：自上而下扫描，用线段树取和达到要求的最少的若干个最大值。
- [Codeforces 1551B2](../src/codeforces/set1/set15/set155/set1551/b2/)：每个值最多保留 `k` 个位置，颜色 `1..k` 循环使用，使各颜色数量相等。
- [Codeforces 2038C](../src/codeforces/set2/set20/set203/set2038/c/)：相等的值两两配成记号，至少要四个记号，最大面积取两种跨度乘积中较大的。
- [Codeforces 2038L](../src/codeforces/set2/set20/set203/set2038/l/)：每根长 60 的木板要切出 18、21、25，最少木板数是 `n + (n+5)/6`。
- [Codeforces 2137D](../src/codeforces/set2/set21/set213/set2137/d/)：声明频次为 `v` 的位置必须拆成大小恰好为 `v` 的组，位置数要能被 `v` 整除。
- [Codeforces 2199C](../src/codeforces/set2/set21/set219/set2199/c/)：最小宽度的两行雷区存在，当且仅当 `k` 模 5 不是 2 或 4，雷按余数分块、间隔为 3。
- [Codeforces 2228C2](../src/codeforces/set2/set22/set222/set2228/c2/)：最接近 `a` 的 `d` 位数由共同前缀、最近的更小或更大数字，以及短一位和长一位的候选组成。
- [Codeforces 2232C2](../src/codeforces/set2/set22/set223/set2232/c2/)：内向的人优先开新桌，外向的人需要开桌时，把之前空着的中间派调去开桌。
- [Codeforces 2245C](../src/codeforces/set2/set22/set224/set2245/c/)：最终 MEX 一定是 `n`，把 `k⊕n` 实现成 `0` 之后的空洞。
- [Codeforces 2253C](../src/codeforces/set2/set22/set225/set2253/c/)：只在行或只在列出现的值分别封顶，再取最多 `n+m-1` 个不同值的最大和。
- [Codeforces 2259D](../src/codeforces/set2/set22/set225/set2259/d/)：只有一个 0 时不可能，否则把一个 0 给 `A`、其余 0 给 `B`、非零给 `C`。
- [Codeforces 359B](../src/codeforces/set0/set3/set350/set359/b/)：前 `k` 对差为 `-1`，其余差为 `+1`，表达式正好等于 `2k`。
- [Codeforces 865A](../src/codeforces/set0/set8/set860/set865/a/)：面额 1 和 2 凑出 `2(A-1)` 恰好有 `A` 种方式，`A = 1` 时只用面额 1。
- [Codeforces 1384A](../src/codeforces/set1/set13/set138/set1384/a/)：下一个串复制上一个串，并翻转下标 `a_i` 处的字符。
- [Codeforces 2192B](../src/codeforces/set2/set21/set219/set2192/b/)：翻转除 `i` 以外的所有人，等价于选全部的 1 或全部的 0，分别看这两个个数的奇偶。
- [Codeforces 2224B](../src/codeforces/set2/set22/set222/set2224/b/)：先放全局最大值，再让前缀 MEX 依次升到 `mex`。
- [Codeforces 2231B](../src/codeforces/set2/set22/set223/set2231/b/)：每次下降给出 `k` 的下界，两次下降之间的上升给出上界，下界不超过上界就是 YES。
- [Codeforces 2266C](../src/codeforces/set2/set22/set226/set2266/c/)：排好序的二进制串是 0 后面接 1，按开头是 0 还是 1 分别计算代价。
- [Codeforces 2280B](../src/codeforces/set2/set22/set228/set2280/b/)：没有相邻 `01` 的串是一段 1 后面接一段 0，用全串 1 的个数和对应前缀里 1 的个数区分。
- [Codeforces 219B](../src/codeforces/set0/set2/set210/set219/b/)：从短到长尝试末尾 9 的长度，填上不超过 `p` 的最大前缀。
- [Codeforces 260A](../src/codeforces/set0/set2/set260/set260/a/)：补一位就能被 `b` 整除，之后的位都可以是 0。
- [Codeforces 266C](../src/codeforces/set0/set2/set260/set266/c/)：从规模 `n` 向下剥离，交换行列后让剩余的 1 都在对角线下方，再递归处理左上角。
- [Codeforces 357B](../src/codeforces/set0/set3/set350/set357/b/)：每支舞最多有一个已经上色的人，其余颜色由这个已知颜色推出。
- [Codeforces 520B](../src/codeforces/set0/set5/set520/set520/b/)：从 `m` 往 `n` 走，奇数只能减一，偶数应当除以二。
- [Codeforces 1095C](../src/codeforces/set1/set10/set109/set1095/c/)：二进制表示的项数最少，把一个 `2^d` 拆成两个 `2^{d-1}` 正好多一项，从最大的幂开始拆到恰好 `k` 项。
- [Codeforces 1332B](../src/codeforces/set1/set13/set133/set1332/b/)：按最小质因子上色，有公因子的数可以同色。
- [Codeforces 1380B](../src/codeforces/set1/set13/set138/set1380/b/)：石头剪刀布里，整串都出能克制对手出现最多的那一招。
- [Codeforces 1933D](../src/codeforces/set1/set19/set193/set1933/d/)：唯一的最小值可以放在末尾并在取模中存活；最小值重复时，看后面是否有不是它倍数的值。
- [Codeforces 2097A](../src/codeforces/set2/set20/set209/set2097/a/)：同一天四注覆盖所有两天模式，否则看一段连续日子的两端是否都有多人下注。
- [Codeforces 2201B](../src/codeforces/set2/set22/set220/set2201/b/)：只有 `n` 到 `2n-1` 的转弯数能构造出来，`1..m` 组成一条重叠链，更大的数各自成对。
- [Codeforces 2200G](../src/codeforces/set2/set22/set220/set2200/g/)：把减法和除法并进加法和乘法，初始值乘上所有因子，加法共享一个按子集大小加权的期望乘积。
- [Codeforces 2215A](../src/codeforces/set2/set22/set221/set2215/a/)：一段长度为 `k` 的同余种子让其余位置互相独立，前缀和给强制窗口计分。
- [Codeforces 2227F](../src/codeforces/set2/set22/set222/set2227/f/)：向右的重力把每列的方块压到最右的空位，总距离是目标位置之和减去原来下标的树状数组。
- [Codeforces 2233D](../src/codeforces/set2/set22/set223/set2233/d/)：每个值的出现必须连成一块，找到第一段过短的块后，只试少数几次交换并重新检查。
- [Codeforces 2244D](../src/codeforces/set2/set22/set224/set2244/d/)：可选的前缀端点把数组分成能独立变号的块，每块贡献其和的绝对值。
- [Codeforces 2252D](../src/codeforces/set2/set22/set225/set2252/d/)：操作交换相邻的同奇偶差分，把每段同奇偶差分升序排序后重建数组。
- [Codeforces 2258B2](../src/codeforces/set2/set22/set225/set2258/b2/)：`2^k` 超过 `m` 时答案是总长度，否则对每个候选段长统计能切出多少段。
- [Codeforces 2278C](../src/codeforces/set2/set22/set227/set2278/c/)：内部有质量至少为 2 的核时答案是总和减 1，内部全是 1 时答案是总和减 `n-1`。
- [Luogu P3514](../src/luogu/set3/p3514/)：最好的偶数和奇数片段和是整根木棍的前缀或后缀，再从两端丢掉若干段就能得到更小的同奇偶和。
- [Luogu P5329](../src/luogu/set5/p5329/)：两次删除后的字符串在相等段之后的第一个字符处分开，同一段内的删除得到相同字符串。
- [Codeforces 2249B](../src/codeforces/set2/set22/set224/set2249/b/)：`n` 左侧的前缀最大值和右侧的后缀最大值迫使压缩后的数组先升后降，每个值的首次出现是确定的。

## 动态规划

- [Codeforces 513D1](../src/codeforces/set0/set5/set510/set513/d1/)：固定的先序标号让每棵子树对应一段连续区间，左右约束变成切分点的范围，记忆化区间构造。
- [Codeforces 513D2](../src/codeforces/set0/set5/set510/set513/d2/)：把每个根的约束压成极端标号后，贪心取最短左子树，用显式栈做到线性。
- [Codeforces 261B](../src/codeforces/set0/set2/set260/set261/b/)：期望等于各 `k` 的概率之和，`k` 人子集的方案数用一次 0-1 背包统计。
- [AtCoder ABC327 E](../src/atcoders/abc/abc300/abc320/abc327/e/)：`dp[k]` 记录恰好选 `k` 场时的最佳加权平均，按 `k` 从大到小更新。
- [Codeforces 2238E](../src/codeforces/set2/set22/set223/set2238/e/)：最少失误等于 `F` 的个数减去最大子段和，DP 对每个假计数保留最小的 Kadane 值。
- [Codeforces 659G](../src/codeforces/set0/set6/set650/set659/g/)：从左到右的 DP 加入单块顶部切割，并通过相邻木板的瓶颈高度延长。
- [Codeforces 2208C](../src/codeforces/set2/set22/set220/set2208/c/)：后缀得分随体力线性缩放，从右向左，跳过保留原值，选取则加上当前收益并乘剩余比例。
- [Codeforces 2158C](../src/codeforces/set2/set21/set215/set2158/c/)：偶数次操作抵消成普通 Kadane，奇数次留下一次未配对的加法，用两状态 Kadane 处理。
- [Codeforces 360C](../src/codeforces/set0/set3/set360/set360/c/)：更大的字符按与上一次失配的距离计贡献，更小的字符并进前缀和。
- [Codeforces 729F](../src/codeforces/set0/set7/set720/set729/f/)：下一次取 `k` 或 `k+1` 张，只有两层 `k` 是活的，从大的 `k` 向下填。
- [Codeforces 1097D](../src/codeforces/set1/set10/set109/set1097/d/)：不同质因子的指数独立变化，单个指数的期望再乘进答案。
- [Codeforces 1245C](../src/codeforces/set1/set12/set124/set1245/c/)：选择只出现在连续的 `u` 或 `n` 里，每一步是斐波那契式的粘连或不粘连。
- [Codeforces 2278F](../src/codeforces/set2/set22/set227/set2278/f/)：合法数组从 `m+2` 出发，按小于两倍的步长降到 2，从右向左统计后缀。
- [Codeforces 354B](../src/codeforces/set0/set3/set350/set354/b/)：一条对角线上的格子用位掩码表示，偶数对角线的一方最小化得分。
- [Codeforces 2193E](../src/codeforces/set2/set21/set219/set2193/e/)：若 `x` 是若干给定因子的乘积，每个也在集合里的倍数 `x·z` 可以把长度加一。
- [Codeforces 2244G](../src/codeforces/set2/set22/set224/set2244/g/)：从左到右 DP，兼容的前驱用树状数组维护前缀最大值。
- [Luogu P3188](../src/luogu/set3/p3188/)：按末尾的 2 的幂分组做背包，再按位合并到剩余容量。
- [Codeforces 1211D](../src/codeforces/set1/set12/set121/set1211/d/)：相差恰好 `k` 倍的评分组成一条链，状态是还能向上配对的人数。
- [Codeforces 2266E](../src/codeforces/set2/set22/set226/set2266/e/)：把 `x` 换成 `p` 个 `x/p` 花费 1，已经不超过 `k` 的值花费 0。
- [AtCoder ABC426 G](../src/atcoders/abc/abc400/abc420/abc426/g/)：离线分治把每个区间询问分给它第一次跨过的中点，再把中点两侧的背包表按容量拼起来。

## 线段树、树状数组与分块

- [AtCoder AALC001 A](../src/atcoders/contest/aalc001/a/)：迭代线段树在父节点保存区间最小值，单点修改后向上走，查询只读两端露出来的节点。
- [AtCoder AALC001 B](../src/atcoders/contest/aalc001/b/)：区间加落在恰好覆盖该区间的节点上，下传标记之后再向下查询。
- [AtCoder AALC001 C](../src/atcoders/contest/aalc001/c/)：节点保存和、最佳前缀和与最佳后缀和，用来找第一个达到阈值的前缀。
- [AtCoder AALC001 D](../src/atcoders/contest/aalc001/d/)：值只有 0、1、2，跨过中点的逆序对只来自左边的 2 与右边的 0 或 1，以及左边的 1 与右边的 0。
- [AtCoder AALC001 E](../src/atcoders/contest/aalc001/e/)：跨中点的三元组只有左 `RG` 乘右 `B`，或左 `R` 乘右 `GB`。
- [AtCoder AALC001 F](../src/atcoders/contest/aalc001/f/)：一段连续相同值要么在一个孩子里，要么是左孩子的相等后缀加右孩子的相等前缀。
- [AtCoder AALC001 G](../src/atcoders/contest/aalc001/g/)：节点保存到四次方的幂和，加 `x` 时从高次向低次改写。
- [AtCoder AALC001 H](../src/atcoders/contest/aalc001/h/)：非负加法让更早的取模都并进最右边的零，一棵求和树状数组加一棵零计数树状数组即可。
- [AtCoder AALC001 I](../src/atcoders/contest/aalc001/i/)：节点保存最佳一段、最佳两段，以及贴着左端、右端或两端的最佳段。
- [AtCoder AALC001 J](../src/atcoders/contest/aalc001/j/)：压缩询问端点，每个原子段保存 1 的个数，翻转就是用段长减去这个个数。
- [AtCoder AALC001 K](../src/atcoders/contest/aalc001/k/)：一棵树状数组计数，一棵求和，插入和删除只影响更大的那些排名。
- [AtCoder AALC001 L](../src/atcoders/contest/aalc001/l/)：懒标记是三个数组槽位的置换，交换是对换，所以新标记按 `lazy[perm[i]]` 复合。
- [AtCoder AALC001 M](../src/atcoders/contest/aalc001/m/)：NAND 按位分开，节点把输入位映射到输出位，区间从左到右复合。
- [AtCoder AALC001 N](../src/atcoders/contest/aalc001/n/)：按行扫描，进入矩形时给对应列加一，离开时减一，覆盖最小值为 0 时用未覆盖列的下标和。
- [AtCoder ABC426 F](../src/atcoders/abc/abc400/abc420/abc426/f/)：懒标记线段树记录每段最小库存和仍有货的商品数，整段都能扣就整段扣，只在卖空的商品处向下。
- [AtCoder ABC327 F](../src/atcoders/abc/abc300/abc320/abc327/f/)：按时间扫描，每个仍有效的苹果对合法左端点做区间加，懒标记线段树维护最大值。
- [Codeforces 1089K](../src/codeforces/set1/set10/set108/set1089/k/)：每个骑士是完成时间的函数 `max(x+sum, fixed)`，合并满足结合律，线段树支持插入、删除和前缀询问。
- [Codeforces 2226E](../src/codeforces/set2/set22/set222/set2226/e/)：前缀答案单调，懒标记线段树维护 Hall 平衡，前缀最小值非负时就把 MEX 往上抬。
- [Codeforces 2249C](../src/codeforces/set2/set22/set224/set2249/c/)：旋转下的前缀块数用懒标记区间加、区间最大的线段树维护。
- [Codeforces 1573B](../src/codeforces/set1/set15/set157/set1573/b/)：按值建区间最小树，找每个偶数下方代价最小的奇数。
- [Codeforces 358A](../src/codeforces/set0/set3/set350/set358/a/)：上半圆相交当且仅当直径真包含地重叠，用区间最大树和区间最小树判断新弦是否与旧弦相交。
- [Codeforces 258E](../src/codeforces/set0/set2/set250/set258/e/)：子树染色落在欧拉序上，线段树统计每个点被覆盖的次数。
- [Codeforces 438D](../src/codeforces/set0/set4/set430/set438/d/)：节点保存和与最大值，最大值已经小于模数的节点可以整段跳过。
- [Codeforces 520D](../src/codeforces/set0/set5/set520/set520/d/)：线段树维护当前合法方块编号的最小值和最大值。
- [Codeforces 994B](../src/codeforces/set0/set9/set990/set994/b/)：按战力从小到大处理，线段树在压缩后的金币值上取最大的 `k` 个之和。
- [Codeforces 2247D2](../src/codeforces/set2/set22/set224/set2247/d2/)：按 2 的幂分段，合并时若左段最大值大于右段最小值，就把需要的 `k` 提到半段长度。
- [Luogu P2448](../src/luogu/set2/p2448/)：压缩被碰到的日子，用树状数组统计这些位置的逆序对。
- [Luogu P9588](../src/luogu/set9/p9588/)：每次追加是一块 `1..x`，全局弹出计数跳过整块，线段树保存每块的最大值直到这块被完全消耗。
- [Luogu P5677](../src/luogu/set5/p5677/)：每个值和排序后最近的邻居配对，右端点到达时把配对插入左端点，树状数组做区间和。
- [Codeforces 2227G](../src/codeforces/set2/set22/set222/set2227/g/)：子数组能缩成一个元素，当且仅当长度为奇数且交替和为正，按奇偶用树状数组计数。

## 分治与 CDQ

- [Luogu P3157](../src/luogu/set3/p3157/)：先算全部逆序对，CDQ 按删除时间用树状数组，让每个还在的数对记到先被删除的那一端。
- [Luogu P3810](../src/luogu/set3/p3810/)：相同三元组先合并，CDQ 按第一维，第二维双指针，第三维用树状数组。
- [Luogu P4093](../src/luogu/set4/p4093/)：每个位置保留原值和修改后的最小、最大值，CDQ 按位置顺序，用树状数组取前缀最大。
- [AtCoder AALC001 系列](../src/atcoders/contest/aalc001/)：多道题把跨中点的贡献单独算出来，再递归处理左右两半。完整说明见各题目录。

## 图论

- [AtCoder ABC327 D](../src/atcoders/abc/abc300/abc320/abc327/d/)：每条约束要求两端颜色不同，图能二分染色就合法，自环直接失败。
- [Codeforces 2245D1](../src/codeforces/set2/set22/set224/set2245/d1/)：对角约束确定每个符号，正负混合的数对变成绝对值顺序的边，拓扑排序后检查环和同号矛盾。
- [Codeforces 60B](../src/codeforces/set0/set0/set060/set060/b/)：在每层的空格以及上下相邻层的同一格之间做 BFS。
- [Codeforces 120F](../src/codeforces/set0/set1/set120/set120/f/)：一次 DFS 保留向下最长的两条链，得到每棵树的直径，再把直径首尾相接。
- [Codeforces 277A](../src/codeforces/set0/set2/set270/set277/a/)：会同一种语言的人在同一个连通块，新语言的数量是连通块数减一。
- [Codeforces 445B](../src/codeforces/set0/set4/set440/set445/b/)：能反应的化学品构成连通块，块内每多一种化学品危险度翻倍。
- [Codeforces 505B](../src/codeforces/set0/set5/set500/set505/b/)：每种颜色建一个并查集，询问统计有多少种颜色已经把两个点连在一起。
- [Codeforces 1167C](../src/codeforces/set1/set11/set116/set1167/c/)：同一组的人并到一起，每个人能听到整个连通块，并查集保存块的大小。
- [Codeforces 1548A](../src/codeforces/set1/set15/set154/set1548/a/)：贵族能留下，当且仅当没有更强的邻居，维护更强邻居数为 0 的点数。
- [Codeforces 316C1](../src/codeforces/set0/set3/set310/set316/c1/)：完成的布局是相邻格子的完美匹配，棋盘染色后变成最小费用流。
- [Codeforces 125E](../src/codeforces/set0/set1/set120/set125/e/)：给首都的边加同一个惩罚，最小生成树里这类边的条数落在一段连续区间，二分找到包含 `k` 的惩罚。
- [Codeforces 147B](../src/codeforces/set0/set1/set140/set147/b/)：零权自环把“恰好 `k` 步且权和为正”变成“长度不超过 `k` 的正环”，用 `(max, +)` 矩阵倍增。
- [Codeforces 813F](../src/codeforces/set0/set8/set810/set813/f/)：边的开关变成线段树上的存活区间，带奇偶和回滚的并查集在叶子处判断二分图。
- [Codeforces 2236G](../src/codeforces/set2/set22/set223/set2236/g/)：非负且异或和不小于和，意味着没有重复的位，询问拆成根路径上两段短臂的不相交掩码计数。
- [Codeforces 2258C](../src/codeforces/set2/set22/set225/set2258/c/)：任意起点的最远城市是直径的一端，先从城市 1 找到一端，再从那一端求直径。
- [Codeforces 2127E](../src/codeforces/set2/set21/set212/set2127/e/)：被强制的点是 DFS 序里相邻同色点的 LCA，给未染色的 LCA 涂上唯一的强制颜色，再把祖先颜色向下传。
- [Codeforces 2244F](../src/codeforces/set2/set22/set224/set2244/f/)：循环移动孩子后，每棵子树仍对应一段连续叶子，自底向上把区间转到最小值开头并合并。
- [Codeforces 2237E](../src/codeforces/set2/set22/set223/set2237/e/)：可交换迫使已知的 `b[i]` 沿着 `a` 的环传播，未分配的定义域环再和同样长度的像环配对。
- [Codeforces 2238C](../src/codeforces/set2/set22/set223/set2238/c/)：不同的子树距离层等于 `n` 个单点，加上每个至少有两个孩子的节点贡献的多分支层。
- [Codeforces 2241E](../src/codeforces/set2/set22/set224/set2241/e/)：三元组路径乘积里只有唯一的中位点指数为奇数，围绕每个平方值统计两侧分量。
- [Codeforces 2276D](../src/codeforces/set2/set22/set227/set2276/d/)：孤立点不能染色，星形有两种染法，其余没有孤立点的图都多于两种。
- [Codeforces 24A](../src/codeforces/set0/set0/set020/set024/a/)：环要变成强连通，只能选两个有向环之一，代价是逆着该方向的边。
- [Codeforces 2211C2](../src/codeforces/set2/set22/set221/set2211/c2/)：相邻的长度为 `k` 的窗口迫使某些位置相等或取定值，用并查集传播这些关系。
- [Codeforces 683H](../src/codeforces/set0/set6/set680/set683/h/)：沿着置换的环走，移动 `k` 天就是在环上前进 `k` 对环长取模。
- [Codeforces 843A](../src/codeforces/set0/set8/set840/set843/a/)：按值排序后，排名回到原下标的映射分解成若干环，每个环是一个子序列。

## 数论与组合计数

- [Codeforces 2189D1](../src/codeforces/set2/set21/set218/set2189/d1/)：按顺序插入时，MEX 为 `k` 当且仅当 `k` 落在更小值的跨度之外，乘积由因子 2 或 `k-1` 组成，用 gcd 去掉 `c` 的质因子。
- [Codeforces 2189D2](../src/codeforces/set2/set21/set218/set2189/d2/)：每个问号先取较小的因子，若乘积仍能被 `c` 整除，再按 2 的赋值差翻转最少的偶数位置。
- [Codeforces 225E](../src/codeforces/set0/set2/set220/set225/e/)：不能写成 `⌊x/2⌋+y+xy` 的数正好是梅森素数指数对应的 `2^{p-1}-1`。
- [Codeforces 735D](../src/codeforces/set0/set7/set730/set735/d/)：最少税款等于把 `n` 拆成质数之和的最少项数：质数是 1，偶数或 `n-2` 是质数是 2，否则是 3。
- [Codeforces 2238D](../src/codeforces/set2/set22/set223/set2238/d/)：`n` 的约数的合法分层至少要 `Ω(n)+ω(n)-1` 层，用最小质因子筛对每个询问求值。
- [Codeforces 2091E](../src/codeforces/set2/set20/set209/set2091/e/)：`lcm/gcd` 是质数，当且仅当较大的数等于较小的数乘一个质数，对每个 `w` 统计 `w·p ≤ n` 的质数。
- [Codeforces 683G](../src/codeforces/set0/set6/set680/set683/g/)：不循环部分和循环部分写成 `(a·(10^m-1)+b)/(10^n·(10^m-1))`，再用 gcd 约分。
- [Codeforces 963A](../src/codeforces/set0/set9/set960/set963/a/)：按重复的符号周期分组，一个周期是短点积，各份构成公比为 `(b/a)^k` 的等比数列。
- [Codeforces 815B](../src/codeforces/set0/set8/set810/set815/b/)：奇数长度缩成以加法开头的偶数行，之后每两行是偶数位和奇数位上的二项式变换。
- [Codeforces 223C](../src/codeforces/set0/set2/set220/set223/c/)：`k` 次前缀和的系数是二项式 `C(k-1+d, d)`，用模意义下的递推预处理后做卷积。
- [Codeforces 306C](../src/codeforces/set0/set3/set300/set306/c/)：固定黑色天数后，剩下的日子分成两段非空白条，再按下降阶乘分配事件。
- [Codeforces 131C](../src/codeforces/set0/set1/set130/set131/c/)：固定男生人数 `x`，每一项是 `C(n, x)` 乘 `C(m, t-x)`。
- [Codeforces 452C](../src/codeforces/set0/set4/set450/set452/c/)：两次抽到同一张实体牌的概率是 `1/n`，否则第二次匹配的概率是 `(m-1)/(mn-1)`。
- [Codeforces 337B](../src/codeforces/set0/set3/set330/set337/b/)：电影贴合宽或高中仍能放下的那一边，空白比例是 1 减去两个匹配比的乘积。
- [Codeforces 30A](../src/codeforces/set0/set0/set030/set030/a/)：把 `A·X^n = B` 化成 `|B|/|A|` 的整数 `n` 次根，负数的偶次幂直接排除。
- [Codeforces 2225D](../src/codeforces/set2/set22/set222/set2225/d/)：包含 `x` 且异或为 0 的段，对应两侧前缀异或相等，模 4 的模式只让 0 和 1 能够配对。
- [Codeforces 2246C](../src/codeforces/set2/set22/set224/set2246/c/)：每个相等值组取偶数个得到零交替和，出现 `-1` 时再统计能翻转恰好一对相邻正数的取法。
- [Codeforces 2275F](../src/codeforces/set2/set22/set227/set2275/f/)：约数个数为奇数意味着乘积是平方，用随机异或哈希记录奇数指数，前缀哈希相同的包就能配成平方。
- [Codeforces 98B](../src/codeforces/set0/set0/set090/set098/b/)：只走 1 的轨道，并在循环上用闭式求出期望，避免在很长的倍增环上做有理数递推。
- [Codeforces 1922B](../src/codeforces/set1/set19/set192/set1922/b/)：2 的幂能组成三角形，只有当两根最长的相等，排序后统计同长度组内的三元组以及再配一根更短的。
- [Codeforces 2196B](../src/codeforces/set2/set21/set219/set2196/b/)：下标差要等于两个值的乘积，值至少为 500 的向两边扫倍数，更小的值只向前看不到 500 步。
- [Codeforces 2275C](../src/codeforces/set2/set22/set227/set2275/c/)：一组用三个同奇偶的位置，同奇偶只有起点相差 2 或 4 时才共享下标。

## 位运算与异或

- [Codeforces 742B](../src/codeforces/set0/set7/set740/set742/b/)：从左向右扫描，值 `v` 只和之前出现过的 `v XOR x` 配对。
- [Codeforces 713A](../src/codeforces/set0/set7/set710/set713/a/)：每位换成奇偶并保留十八位，询问时在左边补偶数位。
- [Codeforces 2171C2](../src/codeforces/set2/set21/set217/set2171/c2/)：全部值的异或是不变量，异或为 0 则平局，否则能改变这个异或最高位的最后位置获胜。
- [Codeforces 2218E](../src/codeforces/set2/set22/set221/set2218/e/)：答案是任意两个元素的最大异或，比较每一对即可。
- [Codeforces 2247D1](../src/codeforces/set2/set22/set224/set2247/d1/)：下标异或不超过 `k` 的交换，要求值不必离开长度为 `2^{h+1}` 的对齐块，按 `k = 2^h` 从小到大试。
- [Codeforces 2254F](../src/codeforces/set2/set22/set225/set2254/f/)：除 `i` 以外的所有人异或 `a_i` 后，多重集合保持不变，排序后比较这个特征。
- [Codeforces 2260C](../src/codeforces/set2/set22/set226/set2260/c/)：`x+y` 不变且是最大异或，最少步数是 `x` 与 `x+y` 在低于某个最高位的那些位上的差。
- [AtCoder ABC250 E](../src/atcoders/abc/abc200/abc250/abc250/e/)：每个不同的值配两个独立的 64 位随机指纹，前缀对首次出现的值做异或，集合相同则指纹相同。

## 博弈

- [Codeforces 493D](../src/codeforces/set0/set4/set490/set493/d/)：棋局只取决于棋盘边长的奇偶，奇数时黑胜，偶数时白胜且第一步是 `(1, 2)`。
- [Codeforces 2181F](../src/codeforces/set2/set21/set218/set2181/f/)：每堆大小为 1 的算一个，若还有更大的堆再加一个，这个化简后的个数为奇数时 Alice 胜。
- [Codeforces 2241F](../src/codeforces/set2/set22/set224/set2241/f/)：去掉不能形成逆序的前导 0 和末尾 1 后，中间存在奇数长度的相同位段就是胜势。
- [Codeforces 120E](../src/codeforces/set0/set1/set120/set120/e/)：先手获胜当且仅当棋盘边长为奇数。
- [Codeforces 150A](../src/codeforces/set0/set1/set150/set150/a/)：质因子少于三个时立刻分出胜负，否则走到两个质因子的数，对手必败。
- [Codeforces 2203D](../src/codeforces/set2/set22/set220/set2203/d/)：统计每个 `b` 能被多少个 `a` 整除，Alice 的独占个数加上共享个数的奇偶，大于 Bob 的独占个数时 Alice 胜。
- [Codeforces 546C](../src/codeforces/set0/set5/set540/set546/c/)：两个队列就是状态，出现重复状态说明游戏不会结束。

## 几何

- [Codeforces 257C](../src/codeforces/set0/set2/set250/set257/c/)：按极角排序后，以原点为心的最小覆盖角等于一整圈减去最大的空档，包括首尾相接的空档。
- [Codeforces 135B](../src/codeforces/set0/set1/set130/set135/b/)：取一条边并旋转 90 度得到正方形的另外两个顶点，再检查剩下四个点是否都是直角。
- [Codeforces 334B](../src/codeforces/set0/set3/set330/set334/b/)：八个点必须是缺了中心的三乘三网格。
- [Codeforces 75E](../src/codeforces/set0/set0/set070/set075/e/)：用岛的内侧半平面裁剪线段，真正穿过内部的弦改走较短的岸。
- [Codeforces 514B](../src/codeforces/set0/set5/set510/set514/b/)：每一枪是过枪口的一条直线，答案是不同方向的个数，用 gcd 约分并把相反的射线合成一个键。
- [AtCoder ABC248 E](../src/atcoders/abc/abc200/abc240/abc248/e/)：`K = 1` 时有无穷多条直线，否则用约分后的斜率和截距标识每条直线，并在它的第一个点处计数。
- [Codeforces 868B](../src/codeforces/set0/set8/set860/set868/b/)：把表盘映射到 43200 个刻度，`t1` 和 `t2` 分成的两段弧里，只要有一段没有指针就能走过去。
- [Codeforces 2135B](../src/codeforces/set2/set21/set213/set2135/b/)：先走到所有锚点之外，两次距离分别含有 `x+y` 和 `-x+y`，相加得到 `y`。
- [Codeforces 926I](../src/codeforces/set0/set9/set920/set926/i/)：把闹钟分钟排在 24 小时的圆上，最长睡眠是相邻闹钟最大间隔减一。
- [Codeforces 342C](../src/codeforces/set0/set3/set340/set342/c/)：侧视图里整层贡献 `2⌊h/r⌋`，剩余高度再按两个整数不等式决定还能放 1、2 还是 3 个。
- [Codeforces 2257D](../src/codeforces/set2/set22/set225/set2257/d/)：面积为 `S` 的矩形形成下降的约数阶梯，前缀面积加二分裁剪每个询问。

## 交互题

- [Codeforces 1406E](../src/codeforces/set1/set14/set140/set1406/e/)：删掉不超过平方根的质数的倍数后，用剩余的最高次幂判断隐藏数；若这些幂的乘积是 1，再按 100 个一组删除大质数。
- [Codeforces 727C](../src/codeforces/set0/set7/set720/set727/c/)：前三个位置的两两之和能还原这三个值，之后每个值只需再问一次和第一个位置的和。
- [Codeforces 2219B2](../src/codeforces/set2/set22/set221/set2219/b2/)：询问大小减去只出现一次的值的个数，为奇数时询问包含重复值的全部三份，用二分定位这三份。每次询问直接写到标准输出。
- [Codeforces 2258C](../src/codeforces/set2/set22/set225/set2258/c/)：从城市 1 逐步加大距离猜测，找到直径的一端后再从那一端询问。

## 字符串与模拟

- [AtCoder ABC282 C](../src/atcoders/abc/abc200/abc280/abc282/c/)：每遇到一个引号就翻转标记，只有标记关闭时才把逗号换成点。
- [Codeforces 81A](../src/codeforces/set0/set0/set080/set081/a/)：新字母和栈顶相同时弹出，等价于反复删除相邻的重复字母。
- [Codeforces 363C](../src/codeforces/set0/set3/set360/set363/c/)：下一个字符若会成为连续第三个相同字母，或会接在一对相同字母后面并与刚写出的字符相同，就不追加。
- [Codeforces 448B](../src/codeforces/set0/set4/set440/set448/b/)：`t` 是 `s` 的子序列时只需删除；`t` 用到的某个字母比 `s` 更多则不可能；字母计数相同则只需重排。
- [Codeforces 683F](../src/codeforces/set0/set6/set680/set683/f/)：跳过空格和标点后读单词，句首和句点后的单词首字母大写，标点紧贴前一个单词。
- [Codeforces 152C](../src/codeforces/set0/set1/set150/set152/c/)：前缀交换让第一个名字在每一列都能取到该列出现过的任意字母，答案是各列选择数的乘积。
- [Codeforces 2241C](../src/codeforces/set2/set22/set224/set2241/c/)：二进制串总能缩到长度 1，只有恰好两段的串会停在 `01` 或 `10`。
- [Codeforces 2233C](../src/codeforces/set2/set22/set223/set2233/c/)：最长正则子序列是贪心匹配数的两倍，把 `k` 次删除分给前缀的 `(` 和后缀的 `)`。
- [Codeforces 1253B](../src/codeforces/set1/set12/set125/set1253/b/)：办公室第一次变空时一天结束，同一天不能重复进入，有人没进就出或结束时还有人在里面都不合法。
- [Codeforces 1250A](../src/codeforces/set1/set12/set125/set1250/a/)：一次点赞把照片和上面一张交换，每张照片记录自己到过的最小和最大下标。
- [Codeforces 417B](../src/codeforces/set0/set4/set410/set417/b/)：每个参赛者已有的值恰好是 `{0, 1, ..., m-1}`，下一个值不能超过已有的不同值个数。
- [Codeforces 315A](../src/codeforces/set0/set3/set310/set315/a/)：瓶子保持关闭，只有当没有别的瓶子能打开它的品牌。
- [Codeforces 270B](../src/codeforces/set0/set2/set270/set270/b/)：没变的线索保持旧的相对顺序，构成新列表的严格递增后缀，答案是 `n` 减去这个后缀的长度。
- [Codeforces 286A](../src/codeforces/set0/set2/set280/set286/a/)：置换作用两次等于反转，其余点组成 4-循环，`n mod 4` 为 0 或 1 时才存在。
- [Codeforces 683E](../src/codeforces/set0/set6/set680/set683/e/)：下一个出场的是剩余“更大编号在前面”的计数为 0 的最小编号，放上他之后前面每个人的计数减一。
- [Codeforces 2227D](../src/codeforces/set2/set22/set222/set2227/d/)：从两个 0 的中点和每个 0 本身向外扩展，同时维护回文内容的 MEX。
- [Codeforces 2230D](../src/codeforces/set2/set22/set223/set2230/d/)：从右向左扫描，用两边各集的下一次出现位置找到观看开始分叉的那一天。
- [Codeforces 2223C](../src/codeforces/set2/set22/set222/set2223/c/)：共享一条路径的询问满足同一个模条件，能整除时沿桶向下，否则按孩子拆开并更新模数。
- [Codeforces 120D](../src/codeforces/set0/set1/set120/set120/d/)：总和必须等于三段之和，再对行和与列和分别尝试三段目标的排列。
- [Codeforces 19A](../src/codeforces/set0/set0/set010/set019/a/)：按积分、净胜球、进球排序，输出排名前一半的队名。
- [Codeforces 38C](../src/codeforces/set0/set0/set030/set038/c/)：对每个不低于 `l` 的条高 `d`，每块木板贡献 `⌊a_i / d⌋` 条。
- [Codeforces 42A](../src/codeforces/set0/set0/set040/set042/a/)：最大比例是各个 `b_i / a_i` 以及 `V / sum(a)` 的最小值。
- [Codeforces 77A](../src/codeforces/set0/set0/set070/set077/a/)：枚举 7 人分成三组的人数，在经验差最小的分法里再排列人员以最大化队内好感。
- [Codeforces 124B](../src/codeforces/set0/set1/set120/set124/b/)：`k ≤ 8`，枚举共用的数位排列，取重排后最大值减最小值的最小者。
- [Codeforces 435C](../src/codeforces/set0/set4/set430/set435/c/)：交替的线段斜向上或斜向下，网格宽度是 `sum(a)`，高度是最高点减最低点。
- [Codeforces 699B](../src/codeforces/set0/set6/set690/set699/b/)：格子 `(i, j)` 能清掉所有墙，当该行墙数加该列墙数，再减去自身是否为墙，等于墙的总数。
- [Codeforces 711B](../src/codeforces/set0/set7/set710/set711/b/)：缺失值是完整一行与含 0 的一行之差，填上后每行、每列和两条对角线的和都要相同。
- [Codeforces 961C](../src/codeforces/set0/set9/set960/set961/c/)：每块有两种棋盘相位的重涂代价，两块取一种相位、另外两块取相反相位。
- [Codeforces 2229C2](../src/codeforces/set2/set22/set222/set2229/c2/)：最后被翻转的位置是正的支点，最佳和等于前缀绝对值、减去支点、再加上原来的后缀。
- [Codeforces 2157C](../src/codeforces/set2/set21/set215/set2157/c/)：只被最小值覆盖的格子填 `k`，同时被最小值和 MEX 覆盖的填 `k+1`，其余按 `i mod k` 填。
- [Codeforces 652A](../src/codeforces/set0/set6/set650/set652/a/)：第一天只有八小时可爬，若白天爬升追不上夜里下滑就永远到不了，否则按每天十二小时的净爬升计算。
- [Codeforces 313C](../src/codeforces/set0/set3/set310/set313/c/)：降序排序后，答案是长度 1、4、16、… 的前缀和之和。
- [Codeforces 1540A](../src/codeforces/set1/set15/set154/set1540/a/)：距离排序后，第 `i` 个距离贡献前面距离之和减去 `i` 倍自身，最大距离再加一次。
- [Codeforces 2205C](../src/codeforces/set2/set22/set220/set2205/c/)：每篇博客收成最后一次出现的顺序，反复追加使 `a+b` 与 `b+a` 拼接更小的那一块。
- [Codeforces 2127C](../src/codeforces/set2/set21/set212/set2127/c/)：每对数变成区间，按左端点排序后，相邻区间重叠则长度和不变，否则加上最小相邻间隔的两倍。
- [Codeforces 2244C](../src/codeforces/set2/set22/set224/set2244/c/)：距离为 `x`、`y` 的交换只在模 `gcd(x, y)` 的同一剩余类里进行，各类内部把值排到位置上。
- [Codeforces 2254C2](../src/codeforces/set2/set22/set225/set2254/c2/)：奇偶位置互不影响，同一奇偶里把 1 从左到右配对，总距离就是相邻交换的次数。
- [Codeforces 2152C](../src/codeforces/set2/set21/set215/set2152/c/)：窗口能清空，当且仅当长度和 1 的个数都是 3 的倍数，代价是长度除以 3，整段交替时再加一。
- [Codeforces 1346E](../src/codeforces/set1/set13/set134/set1346/e/)：交换两个位置时，左边的球可以免费留在右边，也可以花 1 换回来，球到不了的位置保持不可能。
