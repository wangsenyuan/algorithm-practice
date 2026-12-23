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
	var n int
	fmt.Fscan(reader, &n)
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	return solve(a)
}

func solve(a []int) int {
	w := slices.Max(a)
	if w == 1 {
		return -1
	}

	var sum int
	for _, v := range a {
		sum += v
	}

	n := len(a)
	innerOnlyOnes := true
	for i := 1; i < n-1; i++ {
		if a[i] != 1 {
			innerOnlyOnes = false
			break
		}
	}
	if innerOnlyOnes {
		// 内部都不能拆，只能从两端往里滚，每个内部 1 都要丢掉 1
		return sum - (n - 1)
	}

	return sum - 1
}
