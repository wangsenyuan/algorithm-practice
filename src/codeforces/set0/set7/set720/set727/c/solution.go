package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	drive(reader, writer)
}

func drive(reader *bufio.Reader, writer *bufio.Writer) {
	var n int
	fmt.Fscan(reader, &n)
	ask := func(i, j int) int {
		fmt.Fprintf(writer, "? %d %d\n", i, j)
		writer.Flush()
		var sum int
		fmt.Fscan(reader, &sum)
		return sum
	}
	answer := solve(n, ask)
	if answer == nil {
		return // TODO: solve has not been implemented.
	}
	fmt.Fprint(writer, "!")
	for _, x := range answer {
		fmt.Fprint(writer, " ", x)
	}
	fmt.Fprintln(writer)
	writer.Flush()
}

func solve(n int, ask func(int, int) int) []int {
	// a[0] + a[1] = x
	// a[1] + a[2] = y
	// a[0] + a[2] = z
	// a[1] - a[0] = y - z
	// 2 * a[1] = x + y - z
	x := ask(1, 2)
	y := ask(2, 3)
	z := ask(1, 3)
	ans := make([]int, n)
	ans[1] = (x + y - z) / 2
	ans[0] = x - ans[1]
	ans[2] = y - ans[1]
	for i := 3; i < n; i++ {
		tmp := ask(1, i+1)
		ans[i] = tmp - ans[0]
	}
	return ans
}
