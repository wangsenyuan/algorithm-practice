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

	n, d := drive(reader)
	fmt.Fprintln(writer, n, len(d))
	for i, v := range d {
		if i > 0 {
			fmt.Fprint(writer, " ")
		}
		fmt.Fprint(writer, v)
	}
	fmt.Fprintln(writer)
}

func drive(reader *bufio.Reader) (int, []int) {
	var a int
	fmt.Fscan(reader, &a)
	return solve(a)
}

func solve(a int) (int, []int) {
	if a == 1 {
		return 1, []int{1}
	}
	// a > 1
	return 2 * (a - 1), []int{1, 2}
}
