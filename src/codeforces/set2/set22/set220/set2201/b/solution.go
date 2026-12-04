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
		order := drive(reader)
		if order == nil {
			fmt.Fprintln(writer, "NO")
			continue
		}
		fmt.Fprintln(writer, "YES")
		for i, v := range order {
			if i > 0 {
				fmt.Fprint(writer, " ")
			}
			fmt.Fprint(writer, v)
		}
		fmt.Fprintln(writer)
	}
}

func drive(reader *bufio.Reader) []int {
	var n, k int
	fmt.Fscan(reader, &n, &k)
	return solve(n, k)
}

func solve(n int, k int) []int {
	if k < n || 2*n-1 < k {
		return nil
	}
	m := k - n + 1
	var res []int
	if m == 1 {
		res = append(res, 1, 1)
	} else {
		res = append(res, 1, 2)
		for x := 1; x <= m-2; x++ {
			res = append(res, x, x+2)
		}
		res = append(res, m-1, m)
	}
	for x := m + 1; x <= n; x++ {
		res = append(res, x, x)
	}
	return res
}
