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
	boards := make([][]string, 4)
	for k := range boards {
		boards[k] = make([]string, n)
		for i := range n {
			fmt.Fscan(reader, &boards[k][i])
		}
	}
	return solve(boards)
}

func solve(boards [][]string) int {
	n := len(boards[0])
	play := func(board []string) []int {
		// res[0] = 左上角是白色的最小修改数
		res := make([]int, 2)
		for i := range n {
			for j := range n {
				d := (i + j) % 2
				if board[i][j] == '0' {
					res[d^1]++
				} else {
					res[d]++
				}
			}
		}
		return res
	}

	dp := make([][]int, 4)
	for i := range dp {
		dp[i] = play(boards[i])
	}

	// 0 1 2 3
	ans := n * n * 4

	for i := range 4 {
		for j := range 4 {
			if i != j {
				for k := range 4 {
					if k != i && k != j {
						w := 6 - i - j - k
						ans = min(ans, dp[i][0]+dp[j][1]+dp[k][1]+dp[w][0])
						ans = min(ans, dp[i][1]+dp[j][0]+dp[k][0]+dp[w][1])
					}
				}
			}
		}
	}

	return ans
}
