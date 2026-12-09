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
	return solve(n)
}

const inf = 1 << 60

func solve(n int) int {
	// 18 + 21 = 39 left 21
	// 18 + 25 = 43 left 17
	// 21 + 25 = 46 left 14
	// dp[i][j] = 得到i块18, j块21时, 最多可以造出多少块25的
	// 25 + 25 也可以, 21 + 21 也可以
	// dp[i][j][k] = min(..), 分别完成i(18), j(21), k(25)个时, 最优的结果
	// 但是 n = 1000, 这个dp没法搞
	// 那是不是 18 + 21 * 2 = ...
	// 然后把剩余的 18 + 25组合?
	return n + (n+5)/6
}
