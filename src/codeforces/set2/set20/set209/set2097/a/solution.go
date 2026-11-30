package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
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

func drive(reader *bufio.Reader) string {
	var n int
	fmt.Fscan(reader, &n)
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	return solve(a)
}

func solve(a []int) string {
	slices.Sort(a)

	var todo [][]int
	for i := 0; i < len(a); {
		j := i
		for i < len(a) && a[i] == a[j] {
			i++
		}
		todo = append(todo, []int{a[j], i - j})
	}

	for i := 0; i < len(todo); {
		if todo[i][1] == 1 {
			i++
			continue
		}
		if todo[i][1] >= 4 {
			return "Yes"
		}
		i++
		for i < len(todo) && todo[i][0] == todo[i-1][0]+1 {
			if todo[i][1] > 1 {
				return "Yes"
			}
			i++
		}
	}

	return "No"
}
