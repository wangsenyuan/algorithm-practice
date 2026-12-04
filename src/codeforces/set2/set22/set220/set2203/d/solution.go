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

func drive(reader *bufio.Reader) string {
	var n, m int
	fmt.Fscan(reader, &n, &m)
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	b := make([]int, m)
	for i := range m {
		fmt.Fscan(reader, &b[i])
	}
	return solve(a, b)
}

func solve(a []int, b []int) string {
	n := len(a)
	X := n + len(b)
	cnt := make([]int, X+1)
	for _, v := range a {
		cnt[v]++
	}
	// div[y] 是 a 中整除 y 的元素个数。重复的 a 值要分别计入。
	div := make([]int, X+1)
	for i := 1; i <= X; i++ {
		if cnt[i] == 0 {
			continue
		}
		for j := i; j <= X; j += i {
			div[j] += cnt[i]
		}
	}

	var aliceOnly, bobOnly int
	for _, v := range b {
		switch div[v] {
		case 0:
			bobOnly++
		case n:
			aliceOnly++
		}
	}
	both := len(b) - aliceOnly - bobOnly
	if aliceOnly+both%2 > bobOnly {
		return "Alice"
	}
	return "Bob"
}
