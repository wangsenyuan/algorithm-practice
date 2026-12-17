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

	books := drive(reader)
	for i, v := range books {
		if i > 0 {
			fmt.Fprint(writer, " ")
		}
		fmt.Fprint(writer, v)
	}
	fmt.Fprintln(writer)
}

func drive(reader *bufio.Reader) []int {
	var n int
	var k int64
	fmt.Fscan(reader, &n, &k)
	friends := make([]int, n)
	for i := range friends {
		fmt.Fscan(reader, &friends[i])
	}
	return solve(k, friends)
}

func solve(k int64, friends []int) []int {
	n := len(friends)
	ans := make([]int, n)
	for i := range n {
		friends[i]--
		ans[i] = i
	}

	marked := make([]bool, n)
	for i := range n {
		if marked[i] {
			continue
		}
		j := i
		var todo []int
		for !marked[j] {
			marked[j] = true
			todo = append(todo, j)
			j = friends[j]
		}
		w := int(k) % len(todo)
		w = len(todo) - w
		for i1, v := range todo {
			j1 := (i1 + w) % len(todo)
			ans[v] = todo[j1] + 1
		}
	}

	return ans
}
