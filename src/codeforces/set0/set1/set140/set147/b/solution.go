package main

import (
	"bufio"
	"fmt"
	"math/bits"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println(drive(reader))
}

func drive(reader *bufio.Reader) int {
	var n, m int
	fmt.Fscan(reader, &n, &m)
	doors := make([][4]int, m)
	for i := range m {
		fmt.Fscan(reader, &doors[i][0], &doors[i][1], &doors[i][2], &doors[i][3])
	}
	return solve(n, doors)
}

// 没有通路时的权值。任意真实路径的权值和都远大于两个该值之和。
const negWeight = int64(-1) << 60

func solve(n int, doors [][4]int) int {
	if n == 0 {
		return 0
	}
	// f[p][i][j]：从 i 到 j 恰好走 2^p 步的最大权。
	// 0 权自环让「恰好 k 步回到起点且权值和为正」等价于存在长度不超过 k 的正权回路。
	levels := bits.Len(uint(n))
	f := make([][][]int64, levels)
	for p := range levels {
		f[p] = newMatrix(n, negWeight)
	}
	for i := range n {
		f[0][i][i] = 0
	}
	for _, door := range doors {
		u := door[0] - 1
		v := door[1] - 1
		f[0][u][v] = int64(door[2])
		f[0][v][u] = int64(door[3])
	}
	for p := 1; p < levels; p++ {
		mulMaxPlus(f[p], f[p-1], f[p-1])
	}

	cur := newMatrix(n, negWeight)
	for i := range n {
		cur[i][i] = 0
	}
	nxt := newMatrix(n, negWeight)
	length := 0
	for p := levels - 1; p >= 0; p-- {
		step := 1 << p
		if length+step > n {
			continue
		}
		mulMaxPlus(nxt, cur, f[p])
		if hasPositiveLoop(nxt) {
			continue
		}
		cur, nxt = nxt, cur
		length += step
	}
	if length >= n {
		return 0
	}
	return length + 1
}

func newMatrix(n int, fill int64) [][]int64 {
	m := make([][]int64, n)
	for i := range n {
		row := make([]int64, n)
		for j := range n {
			row[j] = fill
		}
		m[i] = row
	}
	return m
}

func mulMaxPlus(c, a, b [][]int64) {
	n := len(a)
	for i := range n {
		ci := c[i]
		for j := range n {
			ci[j] = negWeight
		}
		ai := a[i]
		for t := range n {
			av := ai[t]
			if av == negWeight {
				continue
			}
			bt := b[t]
			for j := range n {
				if s := av + bt[j]; s > ci[j] {
					ci[j] = s
				}
			}
		}
	}
}

func hasPositiveLoop(m [][]int64) bool {
	for i := range m {
		if m[i][i] > 0 {
			return true
		}
	}
	return false
}
