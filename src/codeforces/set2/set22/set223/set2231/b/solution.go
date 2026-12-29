package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var tc int
	fmt.Fscan(reader, &tc)
	for range tc {
		fmt.Fprintln(writer, drive(reader))
	}
}

func drive(reader *bufio.Reader) string {
	var n int
	fmt.Fscan(reader, &n)
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	return solve(a)
}

const inf = 1 << 60

func solve(a []int) string {
	n := len(a)
	lo := 0
	hi := inf
	for i := 1; i < n; {
		if a[i-1] <= a[i] {
			i++
			continue
		}
		// a[i-1] > a[i]
		lo = max(lo, a[i-1]-a[i])
		j := i + 1
		var curMax int
		for j < n && a[j-1] <= a[j] {
			curMax = max(curMax, a[j]-a[j-1])
			j++
		}
		// j == n or a[j-1] > a[j]
		if j < n {
			// a[j-1] 不能变
			hi = min(hi, curMax)
		}
		if lo > hi {
			return "NO"
		}
		i = j
	}
	return "YES"
}
