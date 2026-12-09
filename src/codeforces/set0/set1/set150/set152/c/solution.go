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
	var n, m, k int
	fmt.Fscan(reader, &n, &m, &k)
	names := make([]string, n)
	for i := range names {
		fmt.Fscan(reader, &names[i])
	}
	return solve(names)
}

const mod = 1e9 + 7

func mul(a, b int) int {
	return a * b % mod
}

func solve(names []string) int {
	freq := make([]int, 26)

	ans := 1
	for c := range len(names[0]) {
		clear(freq)
		var cnt int
		for r := range names {
			w := int(names[r][c] - 'A')
			freq[w]++
			if freq[w] == 1 {
				cnt++
			}
		}
		ans = mul(ans, cnt)
	}

	return ans
}
