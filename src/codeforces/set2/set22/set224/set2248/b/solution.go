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

func drive(reader *bufio.Reader) string {
	var n, m int
	fmt.Fscan(reader, &n, &m)
	a := make([]int, n)
	b := make([]int, m)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	for i := range m {
		fmt.Fscan(reader, &b[i])
	}
	return solve(a, b)
}

type pair struct {
	first  int
	second int
}

func solve(a, b []int) string {
	if len(a) < len(b)*2 {
		return "NO"
	}

	var arr []pair
	for _, v := range a {
		arr = append(arr, pair{v, 0})
	}
	for _, v := range b {
		arr = append(arr, pair{v, 1})
	}

	slices.SortFunc(arr, func(a pair, b pair) int {
		return a.first - b.first
	})

	var cnt int
	for _, cur := range arr {
		if cur.second == 0 {
			cnt++
		} else {
			cnt--
		}
		if cnt < 0 {
			return "NO"
		}
	}

	slices.Reverse(arr)
	cnt = 0
	for _, cur := range arr {
		if cur.second == 0 {
			cnt++
		} else {
			cnt--
		}
		if cnt < 0 {
			return "NO"
		}
	}

	return "YES"
}
