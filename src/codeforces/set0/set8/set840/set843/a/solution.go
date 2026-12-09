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

	groups := drive(reader)
	fmt.Fprintln(writer, len(groups))
	for _, g := range groups {
		fmt.Fprint(writer, len(g))
		for _, x := range g {
			fmt.Fprint(writer, " ", x)
		}
		fmt.Fprintln(writer)
	}
}

func drive(reader *bufio.Reader) [][]int {
	var n int
	fmt.Fscan(reader, &n)
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	return solve(a)
}

type pair struct {
	first  int
	second int
}

func solve(a []int) [][]int {
	// 如果 a[i] < a[j], i < j, 那么 i可以和j分在两组
	// 如果 a[i] > a[j], i < j, 那么 i要和j分在一组
	// 但是如果是情况2, 但是j和某个i1 < i分在一起了, 就不需要把i分进去了

	arr := make([]pair, len(a))
	for i, v := range a {
		arr[i] = pair{first: i, second: v}
	}

	slices.SortFunc(arr, func(a, b pair) int {
		return a.second - b.second
	})

	n := len(a)

	pos := make([]int, n)

	for i, cur := range arr {
		pos[i] = cur.first
	}

	var ans [][]int

	marked := make([]bool, n)

	for i := 0; i < len(arr); {
		if marked[i] {
			i++
			continue
		}
		j := i
		var cur []int
		for !marked[j] {
			marked[j] = true
			cur = append(cur, j+1)
			j = pos[j]
		}
		ans = append(ans, cur)
	}

	return ans
}
