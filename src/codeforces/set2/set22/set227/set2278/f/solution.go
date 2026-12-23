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
		fmt.Fprintln(writer, drive(reader))
	}
}

func drive(reader *bufio.Reader) int {
	var n, m int
	fmt.Fscan(reader, &n, &m)
	return solve(n, m)
}

const mod = 998244353

func add(a int, b int) int {
	a += b
	if a >= mod {
		a -= mod
	}
	return a
}

func sub(a int, b int) int {
	return add(a, mod-b)
}

func solve(n, m int) int {
	fp := make([]int, m+3)
	fp[1] = 1
	fp[2] = 1
	for i := n - 1; i > 0; i-- {
		for k := 1; k < len(fp); k++ {
			fp[k] = add(fp[k-1], fp[k])
		}
		nfp := make([]int, m+3)

		for j := 3; j <= m+2; j++ {
			nfp[j] = sub(fp[j], fp[j/2])
		}
		nfp[2] = fp[2]
		nfp[1] = fp[1]

		fp = nfp
	}

	return fp[m+2]
}
