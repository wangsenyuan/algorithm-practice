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
	var n, m int
	fmt.Fscan(reader, &n, &m)
	return solve(n, m)
}

func solve(n, m int) int {
	if n >= m {
		// only subtract
		return n - m
	}
	// n < m
	var ans int
	for n < m {
		if m&1 == 1 {
			m++
		} else {
			m /= 2
		}
		ans++
	}
	return ans + n - m
}
