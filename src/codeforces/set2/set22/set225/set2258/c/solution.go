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
		drive(reader, writer)
	}
}

func drive(reader *bufio.Reader, writer *bufio.Writer) {
	var n int
	fmt.Fscan(reader, &n)
	ask := func(u, v, d int) int {
		fmt.Fprintf(writer, "? %d %d %d\n", u, v, d)
		writer.Flush()
		var res int
		if _, err := fmt.Fscan(reader, &res); err != nil || res == -1 {
			os.Exit(0)
		}
		return res
	}
	u, v, d := solve(n, ask)
	fmt.Fprintf(writer, "! %d %d %d\n", u, v, d)
	writer.Flush()
}

func solve(n int, ask func(u, v, d int) int) (int, int, int) {
	var d int
	play := func(s int) (t int) {
		t = 1
		for i := 1; i <= n; i++ {
			if i == s {
				continue
			}
			for ask(s, i, d+1) > 0 {
				d++
				t = i
			}
		}
		return
	}

	first := play(1)
	second := play(first)
	return first, second, d
}
