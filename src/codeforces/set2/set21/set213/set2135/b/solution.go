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
	anchors := make([][2]int, n)
	for i := range anchors {
		fmt.Fscan(reader, &anchors[i][0], &anchors[i][1])
	}
	ask := func(dir string, k int) int {
		fmt.Fprintf(writer, "? %s %d\n", dir, k)
		return readInt(reader)
	}
	x, y := solve(anchors, ask)
	fmt.Fprintf(writer, "! %d %d\n", x, y)
}

func readInt(reader io.Reader) int {
	var v int
	if _, err := fmt.Fscan(reader, &v); err != nil || v == -1 {
		os.Exit(0)
	}
	return v
}

const step = 1_000_000_000

func solve(anchors [][2]int, ask func(dir string, k int) int) (int, int) {
	best0 := anchors[0][1] - anchors[0][0]
	best1 := anchors[0][0] + anchors[0][1]
	for _, cur := range anchors[1:] {
		best0 = max(best0, cur[1]-cur[0])
		best1 = max(best1, cur[0]+cur[1])
	}

	// Two steps of 1e9 land outside [-1e9, 1e9] on both axes.
	// w = x + y + 4*step - max(ax+ay), at (x+2*step, y+2*step)
	// v = -x + y + 4*step - max(ay-ax), at (x-2*step, y+2*step)
	ask("U", step)
	ask("U", step)
	ask("R", step)
	w := ask("R", step)
	ask("L", step)
	ask("L", step)
	ask("L", step)
	v := ask("L", step)

	y0 := (w + v + best0 + best1 - 8*step) / 2
	x0 := w + best1 - y0 - 4*step
	return x0, y0
}
