package main

import (
	"bufio"
	"fmt"
	"math/bits"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	_, _, res := drive(reader)
	if len(res) == 0 {
		fmt.Fprintln(writer, "NO")
		return
	}

	fmt.Fprintln(writer, "YES")
	for _, v := range res {
		fmt.Fprint(writer, v, " ")
	}
	fmt.Fprintln(writer)
}

func drive(reader *bufio.Reader) (n int, k int, res []int) {
	fmt.Fscan(reader, &n, &k)
	res = solve(n, k)
	return
}

func solve(n int, k int) []int {
	// n = a[0] + pow(2, 0) + a[1] * pow(2, 1) + a[2] * pow(2, 2) + ..
	// a[0] + a[1] + a[2] + ..a[30] = k
	w := bits.OnesCount(uint(n))

	if w > k {
		return nil
	}
	ans := make([]int, 30)
	for i := range 30 {
		ans[i] = (n >> i) & 1
	}
	k -= w
	for d := 29; d > 0 && k > 0; d-- {
		u := min(ans[d], k)
		// 把u个变成1 << d 变成 2 * u个 1 << (d - 1)
		ans[d] -= u
		ans[d-1] += 2 * u
		k -= u
	}
	if k > 0 {
		return nil
	}
	var res []int
	for d, c := range ans {
		for c > 0 {
			res = append(res, 1<<d)
			c--
		}
	}
	return res
}
