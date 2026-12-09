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
	var diffs []int
	n := len(a)
	if n == k {
		return 0
	}
	for i := range n - 1 {
		diffs = append(diffs, a[i+1]-a[i])
	}
	slices.Sort(diffs)
	slices.Reverse(diffs)
	var sum int
	for _, v := range diffs[:k-1] {
		sum += v
	}
	return a[n-1] - a[0] - sum
}
