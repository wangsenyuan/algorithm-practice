package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println(drive(reader))
}

func drive(reader *bufio.Reader) int {
	var n, b int
	fmt.Fscan(reader, &n, &b)
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	return solve(b, a)
}

func solve(b int, a []int) int {
	// 如果前面的v <= b, 那么就是 b - v + w
	// 如果前面的v > b, 应该买不了吧.
	ans := b
	w := a[0]
	for _, v := range a {
		x := b / w
		ans = max(ans, b-x*w+v*x)
		w = min(w, v)
	}

	return ans
}
