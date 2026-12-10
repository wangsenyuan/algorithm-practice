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

func drive(reader *bufio.Reader) int64 {
	var n, m, t int
	fmt.Fscan(reader, &n, &m, &t)
	return solve(n, m, t)
}

func solve(n int, m int, t int) int64 {
	// C(n, 4) * m
	w := max(n, m)
	C := make([][]int, w+1)
	for i := range w + 1 {
		C[i] = make([]int, w+1)
	}
	C[0][0] = 1
	for i := 1; i <= w; i++ {
		C[i][0] = 1
		C[i][i] = 1
		for j := 1; j < i; j++ {
			C[i][j] = C[i-1][j-1] + C[i-1][j]
		}
	}

	var ans int
	// x 个boy
	for x := 4; x <= n && x < t; x++ {
		y := t - x
		if y > m {
			continue
		}
		// y <= m, y >= 1
		ans += C[n][x] * C[m][y]
	}

	return int64(ans)
}
