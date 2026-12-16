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

func drive(reader *bufio.Reader) string {
	var n int
	fmt.Fscan(reader, &n)
	submissions := make([][2]int, n)
	for i := range submissions {
		fmt.Fscan(reader, &submissions[i][0], &submissions[i][1])
	}
	return solve(submissions)
}

func solve(submissions [][2]int) string {
	var mk int
	for _, cur := range submissions {
		mk = max(mk, cur[1])
	}
	seen := make([]map[int]int, mk+1)
	for i := range mk + 1 {
		seen[i] = make(map[int]int)
	}

	for _, cur := range submissions {
		x, k := cur[0], cur[1]
		if x > len(seen[k]) {
			return "NO"
		}
		seen[k][x]++
	}

	return "YES"
}
