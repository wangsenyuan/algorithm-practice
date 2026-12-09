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

	tc := readNum(reader)
	for range tc {
		drive(reader, writer)
	}
}

func drive(reader *bufio.Reader, writer *bufio.Writer) {
	n := readNum(reader)
	if n == -1 {
		os.Exit(0)
	}
	ask := func(a []int, b []int) int {
		fmt.Fprintf(writer, "%d %d", len(a), len(b))
		for _, x := range a {
			fmt.Fprintf(writer, " %d", x)
		}
		for _, x := range b {
			fmt.Fprintf(writer, " %d", x)
		}
		fmt.Fprintln(writer)
		writer.Flush()
		res := readNum(reader)
		if res == -1 {
			os.Exit(0)
		}
		return res
	}
	fmt.Fprintf(writer, "-1 %d\n", solve(n, ask))
	writer.Flush()
}

func readInt(bs []byte, from int, val *int) int {
	i := from
	sign := 1
	if bs[i] == '-' {
		sign = -1
		i++
	}
	tmp := 0
	for i < len(bs) && bs[i] >= '0' && bs[i] <= '9' {
		tmp = tmp*10 + int(bs[i]-'0')
		i++
	}
	*val = tmp * sign
	return i
}

func readNum(reader *bufio.Reader) int {
	bs, err := reader.ReadBytes('\n')
	if err != nil && len(bs) == 0 {
		os.Exit(0)
	}
	var a int
	readInt(bs, 0, &a)
	return a
}

// 任意点的最远点是直径的一个端点。从 1 二分出那个端点，再问它到其余点的最大距离。
func solve(n int, ask func([]int, []int) int) int {
	var todo []int
	for i := 2; i <= n; i++ {
		todo = append(todo, i)
	}
	res := ask([]int{1}, todo)
	for len(todo) > 1 {
		mid := len(todo) / 2
		half := todo[:mid]
		tmp := ask([]int{1}, half)
		if tmp == res {
			todo = half
		} else {
			todo = todo[mid:]
		}
	}
	w := todo[0]
	todo = todo[:0]
	for i := 1; i <= n; i++ {
		if i != w {
			todo = append(todo, i)
		}
	}
	return ask([]int{w}, todo)
}

func solve1(n int, ask func([]int, []int) int) int {
	var res int

	for c := 0; c < 9; c++ {
		// 直径两端的编号至少有一个二进制位不同，按该位划分就能问到直径。
		var a []int
		var b []int
		for i := 0; i < n; i++ {
			if (i>>c)&1 == 0 {
				a = append(a, i+1)
			} else {
				b = append(b, i+1)
			}
		}
		if len(a) == 0 || len(b) == 0 {
			continue
		}
		res = max(res, ask(a, b))
	}

	return res
}
