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
	var n, x0, y0 int
	fmt.Fscan(reader, &n, &x0, &y0)
	points := make([][2]int, n)
	for i := range points {
		fmt.Fscan(reader, &points[i][0], &points[i][1])
	}
	return solve(x0, y0, points)
}

func solve(x0, y0 int, points [][2]int) int {
	todo := make(map[[2]int]int)

	for _, p := range points {
		dx := p[0] - x0
		dy := p[1] - y0
		if dx == 0 && dy == 0 {
			continue
		}
		if dx == 0 {
			todo[[2]int{1, 0}]++
		} else if dy == 0 {
			todo[[2]int{0, 1}]++
		} else {
			c := gcd(abs(dx), abs(dy))
			dx /= c
			dy /= c
			if sign(dx) != sign(dy) {
				todo[[2]int{-abs(dy), abs(dx)}]++
			} else {
				todo[[2]int{abs(dy), abs(dx)}]++
			}
		}
	}

	return max(1, len(todo))
}

func gcd(a int, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func abs(a int) int {
	return max(a, -a)
}

func sign(num int) int {
	if num < 0 {
		return -1
	} else if num > 0 {
		return 1
	}
	return 0
}
