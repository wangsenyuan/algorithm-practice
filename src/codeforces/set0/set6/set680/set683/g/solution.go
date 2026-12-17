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

	fmt.Fprintln(writer, drive(reader))
}

func drive(reader *bufio.Reader) string {
	var s string
	fmt.Fscan(reader, &s)
	return solve(s)
}

func solve(s string) string {
	// 0.a(b)
	s = s[2:]
	var n int
	var a int
	for n < len(s) && s[n] != '(' {
		a = a*10 + int(s[n]-'0')
		n++
	}
	// a / 10^n
	w := pow(10, n)

	var b, m int
	i := n + 1
	for i < len(s) && s[i] != ')' {
		m++
		b = b*10 + int(s[i]-'0')
		i++
	}
	if b == 0 {
		g := gcd(a, w)
		return fmt.Sprintf("%d/%d", a/g, w/g)
	}
	x := a*(pow(10, m)-1) + b
	y := w * (pow(10, m) - 1)
	g := gcd(x, y)
	return fmt.Sprintf("%d/%d", x/g, y/g)
}

func gcd(a, b int) int {
	for b > 0 {
		a, b = b, a%b
	}
	return a
}

func pow(a int, b int) int {
	r := 1
	for b > 0 {
		if b&1 == 1 {
			r *= a
		}
		a *= a
		b >>= 1
	}
	return r
}
