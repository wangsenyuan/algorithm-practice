package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	fmt.Fprintln(writer, drive(reader))
}

func drive(reader *bufio.Reader) int {
	var n, k int
	fmt.Fscan(reader, &n, &k)
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	return solve(a, k)
}

func solve(a []int, k int) int {
	slices.Sort(a)
	n := len(a)
	var sum int
	ans := a[n/2]

	for i := n / 2; i < n; i++ {
		sum += a[i]
		// 看看能否得到a[i] + d
		w := (i-n/2+1)*a[i] - sum
		if w > k {
			break
		}
		ans = a[i] + (k-w)/(i-n/2+1)
		if i+1 < n {
			ans = min(ans, a[i+1])
		}
	}

	return ans
}
