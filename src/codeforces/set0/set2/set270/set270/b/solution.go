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
	var n int
	fmt.Fscan(reader, &n)
	threads := make([]int, n)
	for i := range threads {
		fmt.Fscan(reader, &threads[i])
	}
	return solve(threads)
}

func solve(threads []int) int {
	n := len(threads)
	pos := make([]int, n+1)
	for i, v := range threads {
		pos[v] = i
	}
	var ans int
	var l int
	expect := n
	for i := n - 1; i >= l && expect > 0; {
		if threads[i] == expect {
			ans++
			expect--
			i--
			continue
		}
		// threads[i] != expect
		j := pos[expect]
		for expect > 0 && pos[expect] <= j {
			expect--
		}
		l = j + 1
	}

	return n - ans
}
