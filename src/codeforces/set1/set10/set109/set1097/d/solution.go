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

	fmt.Fprintln(writer, drive(reader))
}

func drive(reader *bufio.Reader) int {
	var n int
	var k int
	fmt.Fscan(reader, &n, &k)
	return solve(n, k)
}

const mod = 1e9 + 7

func add(a int, b int) int {
	return (a + b) % mod
}

func mul(a int, b int) int {
	return a * b % mod
}

func pow(a int, b int) int {
	r := 1
	for b > 0 {
		if b&1 == 1 {
			r = mul(r, a)
		}
		a = mul(a, a)
		b >>= 1
	}
	return r
}

func inverse(num int) int {
	return pow(num, mod-2)
}

func solve(n int, k int) int {
	factors := make(map[int]int)

	for i := 2; i <= n/i; i++ {
		if n%i == 0 {
			var c int
			for n%i == 0 {
				c++
				n /= i
			}
			factors[i] = c
		}
	}

	if n > 1 {
		factors[n] = 1
	}

	var freq []int
	for _, v := range factors {
		freq = append(freq, v)
	}

	slices.Sort(freq)
	freq = slices.Compact(freq)

	fp := make([][]int, len(freq))

	for i, e := range freq {
		dp := make([]int, e+1)
		dp[e] = 1 // 开始时指数就是 e

		// inv[x] = 1 / (x+1)，这里用模逆元
		inv := make([]int, e+1)
		for x := 0; x <= e; x++ {
			inv[x] = inverse(x + 1)
		}

		for range k {
			next := make([]int, e+1)
			suffix := 0

			// next[x] = dp[x]/(x+1) + dp[x+1]/(x+2) + ...
			for x := e; x >= 0; x-- {
				suffix = add(suffix, mul(dp[x], inv[x]))
				next[x] = suffix
			}

			dp = next
		}
		fp[i] = dp
	}

	ans := 1

	for p, e := range factors {
		// dp[x]：当前 p 的指数是 x 的概率
		i, _ := slices.BinarySearch(freq, e)
		dp := fp[i]
		// 计算这个质因数对最终期望的贡献
		expectedP := 0
		power := 1
		base := p % mod
		for x := 0; x <= e; x++ {
			expectedP = add(expectedP, mul(dp[x], power))
			power = mul(power, base)
		}

		ans = mul(ans, expectedP)
	}

	return ans
}
