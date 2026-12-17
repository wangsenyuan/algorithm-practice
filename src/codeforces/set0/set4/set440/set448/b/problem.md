# B. Suffix Structures

[题目链接](https://codeforces.com/problemset/problem/448/B)

**比赛：** [Codeforces Round 256 (Div. 2)](https://codeforces.com/contest/448)

**标签：** implementation, strings, \*1400

time limit per test: 1 second

memory limit per test: 256 megabytes

input: standard input

output: standard output

## 题意

给定两个不同的单词 `s` 和 `t`，要把 `s` 变成 `t`。有两种操作，每种都可无限次使用、顺序任意：

- **后缀自动机（suffix automaton）**：删掉字符串中任意一个字符。
- **后缀数组（suffix array）**：交换字符串中任意两个字符。

判断最少需要哪些结构，输出四种答案之一：

| 输出 | 含义 |
| --- | --- |
| `need tree` | 两种结构都用上也做不到 |
| `automaton` | 只用后缀自动机即可 |
| `array` | 只用后缀数组即可 |
| `both` | 两种都需要 |

题目保证：若能只用后缀数组解决，则不可能只用后缀自动机解决；反之亦然（即 `array` 与 `automaton` 不会同时成立）。

## 约束

- 单组数据
- `s`, `t` 非空且互不相同，只含小写英文字母，长度不超过 `100`

## 输入

第一行单词 `s`，第二行单词 `t`。

## 输出

一行，输出 `need tree`、`automaton`、`array`、`both` 之一。

## 样例

### 样例 1

输入

```
automaton
tomat
```

输出

```
automaton
```

### 样例 2

输入

```
array
arary
```

输出

```
array
```

### 样例 3

输入

```
both
hot
```

输出

```
both
```

### 样例 4

输入

```
need
tree
```

输出

```
need tree
```

### 样例说明

样例 3 中，先用后缀自动机删掉 `both` 的首字符得到 `oth`，再用后缀数组做两次交换得到 `hot`。

I/O and the official samples are in place. `solve` is left as a TODO.
