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
	n := len(a)
	// 每个位置当谷底。一侧反复取最大值，它远离谷底的那一侧全部删掉。
	// 递减栈里留下的就是还能保留的元素，哨兵比所有值都大。
	dl := make([]int, n)
	stack := []int{n + 1}
	for i, v := range a {
		for stack[len(stack)-1] < v {
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, v)
		dl[i] = i + 1 - (len(stack) - 1)
	}

	dr := make([]int, n)
	stack = []int{n + 1}
	for i := n - 1; i >= 0; i-- {
		for stack[len(stack)-1] < a[i] {
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, a[i])
		dr[i] = n - i - (len(stack) - 1)
	}

	ans := n
	for i := range n {
		ans = min(ans, dl[i]+dr[i])
	}
	return ans
}
