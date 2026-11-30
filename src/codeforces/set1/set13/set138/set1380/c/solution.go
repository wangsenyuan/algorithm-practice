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

	var tc int
	fmt.Fscan(reader, &tc)
	for range tc {
		fmt.Fprintln(writer, drive(reader))
	}
}

func drive(reader *bufio.Reader) int {
	var n, x int
	fmt.Fscan(reader, &n, &x)
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	return solve(a, x)
}

func solve(a []int, x int) int {
	slices.Sort(a)
	slices.Reverse(a)
	var ans int
	var last int
	for i, v := range a {
		if (i-last+1)*v >= x {
			ans++
			last = i + 1
		}
	}
	return ans
}
