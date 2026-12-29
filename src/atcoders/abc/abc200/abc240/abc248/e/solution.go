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
	var n, k int
	fmt.Fscan(reader, &n, &k)
	x := make([]int, n)
	y := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &x[i], &y[i])
	}
	return solve(k, x, y)
}

type pair struct {
	first  int
	second int
}

func (a pair) mul(b pair) pair {
	// a * b
	w := a.first * b.first
	v := a.second * b.second
	if sign(w) == sign(v) {
		w = abs(w)
		v = abs(v)
	} else {
		w = -abs(w)
		v = abs(v)
	}
	c := gcd(abs(w), abs(v))
	return pair{w / c, v / c}
}

func (a pair) add(b pair) pair {
	// a + b
	w := a.first*b.second + a.second*b.first
	v := a.second * b.second
	if sign(w) == sign(v) {
		w = abs(w)
		v = abs(v)
	} else {
		w = -abs(w)
		v = abs(v)
	}
	c := gcd(abs(w), abs(v))
	return pair{w / c, v / c}
}

func (a pair) neg() pair {
	return pair{-a.first, a.second}
}

func (a pair) sub(b pair) pair {
	return a.add(b.neg())
}

// y = k * x + d
type line struct {
	k pair
	d pair
}

func solve(k int, x, y []int) string {
	if k == 1 {
		return "Infinity"
	}
	n := len(x)

	vis := make(map[line]int)
	cnt := make(map[line]int)
	var ans int
	for i := range n {
		var todo []line
		for j := i + 1; j < n; j++ {
			dx := x[j] - x[i]
			dy := y[j] - y[i]
			var l line
			if dx == 0 {
				l = line{pair{1, 0}, pair{x[i], 0}}
			} else if dy == 0 {
				l = line{pair{0, 1}, pair{0, y[i]}}
			} else {
				// 斜线
				if sign(dx) == sign(dy) {
					dx = abs(dx)
					dy = abs(dy)
				} else {
					dx = abs(dx)
					dy = -abs(dy)
				}
				g := gcd(dx, abs(dy))
				dx /= g
				dy /= g
				k := pair{dy, dx}
				// y0 = k * x0 + d
				// d = y0 - k * x0
				d := calc(y[i], k, x[i])
				l = line{k, d}
			}
			if _, ok := vis[l]; !ok {
				todo = append(todo, l)
				vis[l]++
			}
			cnt[l]++
		}
		for _, l := range todo {
			if cnt[l] >= k-1 {
				ans++
			}
		}
	}

	return fmt.Sprintf("%d", ans)
}

func calc(y int, k pair, x int) pair {
	// y = k * x + d
	return pair{y, 1}.sub(k.mul(pair{x, 1}))
}

func gcd(a int, b int) int {
	for b > 0 {
		a, b = b, a%b
	}
	return a
}
func abs(num int) int {
	return max(num, -num)
}

func sign(num int) int {
	if num < 0 {
		return -1
	}
	if num > 0 {
		return 1
	}
	return 0
}
