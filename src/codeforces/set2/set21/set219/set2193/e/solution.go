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
		res := drive(reader)
		for i, v := range res {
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
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	return solve(a)
}

func solve(a []int) []int {
	// f[i] = prod a[?] 最少的数量
	n := len(a)
	f := make([]int, n+1)
	for i := range n + 1 {
		f[i] = -1
	}
	for _, v := range a {
		f[v] = 1
	}

	for x := 2; x <= n; x++ {
		if f[x] != -1 {
			for y := 2 * x; y <= n; y += x {
				if f[y/x] != -1 && (f[y] == -1 || f[y] > f[x]+f[y/x]) {
					f[y] = f[x] + f[y/x]
				}
			}
		}
	}

	return f[1:]
}
