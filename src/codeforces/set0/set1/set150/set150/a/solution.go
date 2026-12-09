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

	winner, move := drive(reader)
	fmt.Fprintln(writer, winner)
	if winner == 1 {
		fmt.Fprintln(writer, move)
	}
}

func drive(reader *bufio.Reader) (int, int) {
	var q int
	fmt.Fscan(reader, &q)
	return solve(q)
}

func solve(q int) (int, int) {
	if q == 1 {
		return 1, 0
	}
	var factors []int
	w := q
	for i := 2; i <= w/i; i++ {
		for w%i == 0 {
			factors = append(factors, i)
			w /= i
		}
	}
	if w > 1 {
		factors = append(factors, w)
	}
	if len(factors) == 1 {
		return 1, 0
	}
	if len(factors) == 2 {
		return 2, 0
	}
	return 1, factors[0] * factors[1]
}
