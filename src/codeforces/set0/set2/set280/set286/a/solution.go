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

	p := drive(reader)
	if p == nil {
		fmt.Fprintln(writer, -1)
		return
	}
	for i, v := range p {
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
	return solve(n)
}

func solve(n int) []int {
	if n%4 > 1 {
		return nil
	}
	p := make([]int, n)
	for a := 1; a*2 < n+1; a += 2 {
		b := a + 1
		revA := n - a + 1
		revB := n - b + 1
		p[a-1] = b
		p[b-1] = revA
		p[revA-1] = revB
		p[revB-1] = a
	}
	if n%2 == 1 {
		p[n/2] = n/2 + 1
	}
	return p
}
