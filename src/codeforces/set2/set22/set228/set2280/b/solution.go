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

	tc := readInt(reader)
	for range tc {
		drive(reader, writer)
	}
}

func drive(reader *bufio.Reader, writer *bufio.Writer) {
	n := readInt(reader)
	ask := func(l, r int) int {
		fmt.Fprintf(writer, "? %d %d\n", l, r)
		writer.Flush()
		return readInt(reader)
	}
	fmt.Fprintln(writer, solve(n, ask))
	writer.Flush()
}

func readInt(reader *bufio.Reader) int {
	var v int
	if _, err := fmt.Fscan(reader, &v); err != nil || v == -1 {
		os.Exit(0)
	}
	return v
}

// 不含相邻 01 的串只能是 1*0*。先数出 1 的个数 x。
// 前 x 位全是 1 时，剩下只能是 0；否则某个 0 在某个 1 前面。
func solve(n int, ask func(l, r int) int) string {
	ones := ask(1, n)
	if ones == 0 {
		return "! NO"
	}
	if ask(1, ones) == ones {
		return "! NO"
	}
	return "! YES"
}
