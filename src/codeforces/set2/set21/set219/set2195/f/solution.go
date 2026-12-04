package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var tc int
	fmt.Fscan(reader, &tc)
	for range tc {
		ans := drive(reader)
		for i, v := range ans {
			if i > 0 {
				fmt.Fprint(writer, " ")
			}
			fmt.Fprint(writer, v)
		}
		fmt.Fprintln(writer)
	}
}

func drive(reader *bufio.Reader) []int {
	var n int
	fmt.Fscan(reader, &n)
	f := make([][3]int, n)
	for i := range n {
		fmt.Fscan(reader, &f[i][0], &f[i][1], &f[i][2])
	}
	return solve(f)
}

func solve(f [][3]int) []int {
	n := len(f)
	id := make([]int, n)
	for i := range n {
		id[i] = i
	}
	// a 小的在无穷远处更低；a 相同时 c 小的更低
	sort.Slice(id, func(i int, j int) bool {
		if f[id[i]][0] != f[id[j]][0] {
			return f[id[i]][0] < f[id[j]][0]
		}
		return f[id[i]][2] < f[id[j]][2]
	})

	check := func(i int, j int) int {
		if i == j {
			return 0
		}
		// i != j
		a := f[id[i]][0] - f[id[j]][0]
		b := f[id[i]][1] - f[id[j]][1]
		c := f[id[i]][2] - f[id[j]][2]
		// a、b 都相同，差是非零常数，始终独立
		if a == 0 && b == 0 {
			if c > 0 {
				return 1
			}
			return -1
		}
		if b*b-4*a*c >= 0 {
			return 0
		}
		// 如果 b^2 - 4ac < 0 无解, 那么独立
		if c > 0 {
			return 1
		}
		return -1
	}

	dp := make([]int, n)

	for i := range n {
		dp[i] = 1
		for j := range i {
			if check(j, i) < 0 {
				dp[i] = max(dp[i], dp[j]+1)
			}
		}
	}
	fp := make([]int, n)
	for i := n - 1; i >= 0; i-- {
		fp[i] = 1
		for j := n - 1; j > i; j-- {
			if check(i, j) < 0 {
				fp[i] = max(fp[i], fp[j]+1)
			}
		}
	}
	ans := make([]int, n)
	for i := range n {
		ans[id[i]] = dp[i] + fp[i] - 1
	}

	return ans
}
