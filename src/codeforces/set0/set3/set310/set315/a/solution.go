package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println(drive(reader))
}

func drive(reader *bufio.Reader) int {
	var n int
	fmt.Fscan(reader, &n)
	bottles := make([][2]int, n)
	for i := range bottles {
		fmt.Fscan(reader, &bottles[i][0], &bottles[i][1])
	}
	return solve(bottles)
}

func solve(bottles [][2]int) int {
	var limit int
	for _, cur := range bottles {
		limit = max(limit, cur[0], cur[1])
	}

	ok := make([]bool, limit+1)
	special := make([]int, limit+1)

	for _, cur := range bottles {
		a, b := cur[0], cur[1]
		if a != b {
			ok[b] = true
		} else {
			special[a]++
		}
	}

	var ans int
	for _, cur := range bottles {
		a := cur[0]
		// A bottle opens every other bottle of brand b, including when a == b.
		// It stays closed only when no different bottle opens its own brand.
		if a == cur[1] {
			if special[a] == 1 && !ok[a] {
				ans++
			}
		} else if !ok[a] && special[a] == 0 {
			ans++
		}
	}

	return ans
}
