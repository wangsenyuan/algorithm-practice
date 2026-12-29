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

func drive(reader *bufio.Reader) string {
	var n int
	var s string
	fmt.Fscan(reader, &n, &s)
	_ = n
	return solve(s)
}

func solve(s string) string {
	buf := []byte(s)

	var enclosed bool

	for i := range len(s) {
		if s[i] == '"' {
			enclosed = !enclosed
		} else if s[i] == ',' && !enclosed {
			buf[i] = '.'
		}
	}

	return string(buf)
}
