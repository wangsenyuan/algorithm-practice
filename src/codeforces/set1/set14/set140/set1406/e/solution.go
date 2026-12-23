package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	var n int
	fmt.Fscan(os.Stdin, &n)
	drive(n, os.Stdin, os.Stdout)
}

func drive(n int, reader io.Reader, writer io.Writer) {
	askA := func(a int) int {
		fmt.Fprintln(writer, "A", a)
		return readInt(reader)
	}
	askB := func(a int) int {
		fmt.Fprintln(writer, "B", a)
		return readInt(reader)
	}
	x := solve(n, askA, askB)
	fmt.Fprintln(writer, "C", x)
}

func readInt(reader io.Reader) int {
	var v int
	if _, err := fmt.Fscan(reader, &v); err != nil || v == -1 {
		os.Exit(0)
	}
	return v
}

func solve(n int, askA func(int) int, askB func(int) int) int {
	if n == 1 {
		return 1
	}
	primes := sieve(n)
	limit := 1
	for (limit+1)*(limit+1) <= n {
		limit++
	}

	x := 1
	for _, p := range primes {
		if p > limit {
			break
		}
		askB(p)
		cur := p
		for cur*p <= n {
			cur *= p
		}
		for cur > 1 {
			if askA(cur) == 1 {
				x *= cur
				break
			}
			cur /= p
		}
	}

	var large []int
	for _, p := range primes {
		if p > limit {
			large = append(large, p)
		}
	}

	if x == 1 {
		remain := askA(1)
		const block = 100
		for i := 0; i < len(large); i += block {
			end := min(i+block, len(large))
			for j := i; j < end; j++ {
				askB(large[j])
			}
			next := askA(1)
			if remain-next == end-i {
				remain = next
				continue
			}
			for j := i; j < end; j++ {
				if askA(large[j]) == 1 {
					x = large[j]
					break
				}
			}
			break
		}
		return x
	}

	for _, p := range large {
		if x*p <= n && askA(x*p) == 1 {
			x *= p
			break
		}
	}
	return x
}

func sieve(n int) []int {
	comp := make([]bool, n+1)
	var primes []int
	for i := 2; i <= n; i++ {
		if comp[i] {
			continue
		}
		primes = append(primes, i)
		if i > n/i {
			continue
		}
		for j := i * i; j <= n; j += i {
			comp[j] = true
		}
	}
	return primes
}
