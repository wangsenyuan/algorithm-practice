package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var tc int
	fmt.Fscan(reader, &tc)
	for range tc {
		fmt.Fprintln(writer, drive(reader))
	}
}

func drive(reader *bufio.Reader) int64 {
	var n int
	fmt.Fscan(reader, &n)
	return solve(n)
}

const N = 1e7 + 10

var primes []int

func init() {
	lpf := make([]int, N)
	for i := 2; i < N; i++ {
		if lpf[i] == 0 {
			lpf[i] = i
			primes = append(primes, i)
		}
		for _, j := range primes {
			if i*j >= N {
				break
			}
			lpf[i*j] = j
			if i%j == 0 {
				break
			}
		}
	}
}

func solve(n int) int64 {
	// lcm(a, b) / gcd(a, b) = a * b / (g * g)
	// g = a, 且 b = a * 质数
	var ans int
	for w := 1; w < n; w++ {
		j := sort.Search(len(primes), func(j int) bool {
			return w*primes[j] > n
		})
		ans += j
	}

	return int64(ans)
}
