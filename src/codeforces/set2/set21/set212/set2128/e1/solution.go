package main

import (
	"bufio"
	"fmt"
	"os"
)

type submedian struct {
	v int
	l int
	r int
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var tc int
	fmt.Fscan(reader, &tc)
	for range tc {
		ans := drive(reader)
		fmt.Fprintln(writer, ans.v, ans.l, ans.r)
	}
}

func drive(reader *bufio.Reader) submedian {
	var n, k int
	fmt.Fscan(reader, &n, &k)
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	return solve(k, a)
}

func solve(k int, a []int) submedian {
	n := len(a)
	pref := make([]int, n+1)
	// >= v 记 +1，否则 -1。前缀和与下标同奇偶，
	// 所以子段和 >= 0 正好是「至少 ceil(长度/2) 个元素 >= v」。
	// 最大的这种 v 一定也满足另一侧「至少一半个元素 <= v」。
	check := func(v int) (int, int, bool) {
		for i := 1; i <= n; i++ {
			pref[i] = pref[i-1] - 1
			if a[i-1] >= v {
				pref[i] = pref[i-1] + 1
			}
		}
		minP, minJ := pref[0], 0
		for r := k; r <= n; r++ {
			j := r - k
			if pref[j] < minP {
				minP, minJ = pref[j], j
			}
			if pref[r] >= minP {
				return minJ + 1, r, true
			}
		}
		return 0, 0, false
	}

	lo, hi := 1, n
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if _, _, ok := check(mid); ok {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	l, r, _ := check(lo)
	return submedian{lo, l, r}
}
