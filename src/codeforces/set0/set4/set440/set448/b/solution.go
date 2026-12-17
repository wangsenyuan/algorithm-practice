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
	var s, t string
	fmt.Fscan(reader, &s, &t)
	return solve(s, t)
}

func solve(s, t string) string {
	if len(s) < len(t) {
		return "need tree"
	}
	// len(s) >= len(t)
	if checkAutomation(s, t) {
		return "automaton"
	}

	freq := make([]int, 26)
	for _, v := range s {
		freq[int(v-'a')]++
	}

	for _, v := range t {
		w := int(v - 'a')
		freq[w]--
		if freq[w] < 0 {
			return "need tree"
		}
	}

	for _, v := range freq {
		if v > 0 {
			return "both"
		}
	}

	return "array"
}

func checkAutomation(s string, t string) bool {
	i, j := len(s), len(t)

	for i > 0 && j > 0 {
		if s[i-1] == t[j-1] {
			i--
			j--
		} else {
			i--
		}
	}

	return j == 0
}
