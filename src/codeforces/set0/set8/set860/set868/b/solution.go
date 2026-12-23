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
	var h, m, s, t1, t2 int
	fmt.Fscan(reader, &h, &m, &s, &t1, &t2)
	return solve(h, m, s, t1, t2)
}

func solve(h, m, s, t1, t2 int) string {
	hands := []int{
		(h%12)*3600 + m*60 + s,
		(m*60 + s) * 12,
		s * 720,
	}
	from := (t1 % 12) * 3600
	to := (t2 % 12) * 3600
	if clearArc(from, to, hands) || clearArc(to, from, hands) {
		return "YES"
	}
	return "NO"
}

func clearArc(from, to int, hands []int) bool {
	for _, p := range hands {
		if onArc(from, to, p) {
			return false
		}
	}
	return true
}

func onArc(from, to, p int) bool {
	if from < to {
		return from < p && p < to
	}
	return p > from || p < to
}
