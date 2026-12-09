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
	var n, w, b int
	fmt.Fscan(reader, &n, &w, &b)
	return solve(n, w, b)
}

const mod = 1000000009

func mul(nums ...int) int {
	res := 1
	for _, num := range nums {
		res *= num
		res %= mod
	}
	return res
}

func add(a int, b int) int {
	a += b
	if a >= mod {
		a -= mod
	}
	return a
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

func solve(n, w, b int) int {
	m := max(n, w, b)
	F := make([]int, m+1)
	I := make([]int, m+1)

	F[0] = 1
	for i := 1; i <= m; i++ {
		F[i] = mul(i, F[i-1])
	}
	I[m] = pow(F[m], mod-2)
	for i := m - 1; i >= 0; i-- {
		I[i] = mul(i+1, I[i+1])
	}

	nCr := func(n int, r int) int {
		if n < r || r < 0 {
			return 0
		}
		return mul(F[n], mul(I[r], I[n-r]))
	}

	var ans int

	for x := 1; x <= b && x <= n-2; x++ {
		y := n - x
		if y > w {
			continue
		}
		cur := mul(n-x-1, F[b], nCr(b-1, x-1), F[w], nCr(w-1, y-1))
		ans = add(ans, cur)
	}

	return ans
}
