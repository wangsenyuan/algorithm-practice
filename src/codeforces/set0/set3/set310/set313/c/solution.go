package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println(drive(reader))
}

func drive(reader *bufio.Reader) int64 {
	var n int
	fmt.Fscan(reader, &n)
	nums := make([]int, n)
	for i := range nums {
		fmt.Fscan(reader, &nums[i])
	}
	return solve(nums)
}

func solve(nums []int) int64 {
	slices.Sort(nums)
	slices.Reverse(nums)
	n := len(nums)

	pref := make([]int, n+1)
	for i, v := range nums {
		pref[i+1] = pref[i] + v
	}
	var res int
	for steps := 1; steps <= n; steps *= 4 {
		res += pref[steps]
	}

	return int64(res)
}
