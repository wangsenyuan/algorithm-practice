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

	fmt.Fprintln(writer, drive(reader))
}

func drive(reader *bufio.Reader) int {
	var n, t int
	fmt.Fscan(reader, &n, &t)
	books := make([]int, n)
	for i := range books {
		fmt.Fscan(reader, &books[i])
	}
	return solve(t, books)
}

func solve(t int, books []int) int {
	var best int
	n := len(books)
	var sum int
	for i, r := 0, 0; i < n; i++ {
		for r < n && sum+books[r] <= t {
			sum += books[r]
			r++
		}
		best = max(best, r-i)
		sum -= books[i]
	}
	return best
}
