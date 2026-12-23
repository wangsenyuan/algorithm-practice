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

	order := drive(reader)
	for i, v := range order {
		if i > 0 {
			fmt.Fprint(writer, " ")
		}
		fmt.Fprint(writer, v)
	}
	fmt.Fprintln(writer)
}

func drive(reader *bufio.Reader) []int {
	var n int
	fmt.Fscan(reader, &n)
	ahead := make([]int, n)
	for i := range ahead {
		fmt.Fscan(reader, &ahead[i])
	}
	return solve(ahead)
}

func solve(ahead []int) []int {
	var first int

	n := len(ahead)

	res := make([]int, n)

	for first < n {
		// 先找到first后面第一个a[i] = 0 的数
		pos := 0
		for pos < n && ahead[pos] != 0 {
			pos++
		}
		res[first] = pos + 1
		for i := 0; i <= pos; i++ {
			ahead[i]--
		}
		first++
	}
	return res
}
