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
	var n, a, b, k int
	var s string
	fmt.Fscan(reader, &n, &a, &b, &k, &s)
	return solve(n, a, b, s)
}

const mod = 1e9 + 9

func mul(nums ...int) int {
	res := 1
	for _, num := range nums {
		res = (res * num) % mod
	}
	return res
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

func inverse(a int) int {
	return pow(a, mod-2)
}

func add(nums ...int) int {
	res := 0
	for _, num := range nums {
		res = (res + num) % mod
	}
	return res
}

func sub(a, b int) int {
	return add(a, mod-b)
}

func solve(n int, a int, b int, s string) int {
	var sum int
	k := len(s)
	for i := range k {
		if s[i] == '+' {
			sum = add(sum, mul(pow(a, n-i), pow(b, i)))
		} else {
			sum = sub(sum, mul(pow(a, n-i), pow(b, i)))
		}
	}
	m := (n + 1) / k

	q := pow(mul(b, inverse(a)), k)
	if q == 1 {
		return mul(sum, m)
	}
	// (q^m - 1) · (q - 1)^{-1}
	prod := mul(sub(pow(q, m), 1), inverse(sub(q, 1)))

	return mul(sum, prod)
}
