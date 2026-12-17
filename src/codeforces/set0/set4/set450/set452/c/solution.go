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

	fmt.Fprintf(writer, "%.16f\n", drive(reader))
}

func drive(reader *bufio.Reader) float64 {
	var n, m int
	fmt.Fscan(reader, &n, &m)
	return solve(n, m)
}

func solve(n, m int) float64 {
	total := float64(n) * float64(m)
	if total == 1 {
		// n = m = 1: only one card in the whole pile, the trick always succeeds.
		return 1
	}
	// P = 1/n (same position) + (n-1)/n * (m-1)/(mn-1) (two different cards)
	//   = (2mn - n - m) / (n(mn-1))
	return (2*total - float64(n) - float64(m)) / (float64(n) * (total - 1))
}
