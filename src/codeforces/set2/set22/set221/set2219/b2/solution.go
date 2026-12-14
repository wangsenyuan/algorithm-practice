package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	var tc int
	fmt.Fscan(os.Stdin, &tc)
	for range tc {
		drive(os.Stdin, os.Stdout)
	}
}

func drive(reader io.Reader, writer io.Writer) {
	var n int
	fmt.Fscan(reader, &n)
	ask := func(idx []int) int {
		fmt.Fprint(writer, "? ", len(idx))
		for _, s := range idx {
			fmt.Fprint(writer, " ", s)
		}
		fmt.Fprintln(writer)
		var res int
		fmt.Fscan(reader, &res)
		return res
	}
	x, y, z := solve(n, ask)
	fmt.Fprintf(writer, "! %d %d %d\n", x, y, z)
}

func solve(n int, ask func(idx []int) int) (int, int, int) {
	n = n*2 + 1
	play := func(l int, r int, must []int) int {
		for l < r {
			mid := (l + r) / 2
			var todo []int
			for i := range mid {
				todo = append(todo, i+1)
			}
			for _, v := range must {
				todo = append(todo, v+1)
			}
			w := len(todo) - ask(todo)
			if w%2 == 1 {
				r = mid
			} else {
				l = mid + 1
			}
		}

		return r - 1
	}

	z := play(0, n, nil)
	y := play(0, z, []int{z})
	x := play(0, y, []int{y, z})
	return x + 1, y + 1, z + 1
}
