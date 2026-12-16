package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect int) {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(s))
	res := drive(reader)
	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `2 3
1 1 2
2 3 3
`, 2)
}

func TestSample2(t *testing.T) {
	runSample(t, `3 4
1 3 2 6
2 1 5 6
4 4 5 3
`, 4)
}

func TestExhaustiveTwoByThree(t *testing.T) {
	var arrangements [][]int
	counts := []int{2, 2, 2}
	current := make([]int, 6)
	var generate func(int)
	generate = func(pos int) {
		if pos == len(current) {
			arrangements = append(arrangements, append([]int(nil), current...))
			return
		}
		for value := range counts {
			if counts[value] > 0 {
				counts[value]--
				current[pos] = value + 1
				generate(pos + 1)
				counts[value]++
			}
		}
	}
	generate(0)
	for _, initial := range arrangements {
		best := 6
		for _, target := range arrangements {
			var positions [4][]int
			for i, value := range target {
				positions[value] = append(positions[value], i)
			}
			valid := true
			for value := 1; value <= 3; value++ {
				a, b := positions[value][0], positions[value][1]
				if !(b-a == 3 || (b-a == 1 && a/3 == b/3)) {
					valid = false
					break
				}
			}
			if valid {
				moves := 0
				for i := range initial {
					if initial[i] != target[i] {
						moves++
					}
				}
				best = min(best, moves)
			}
		}
		grid := [][]int{initial[:3], initial[3:]}
		if got := solve(grid); got != best {
			t.Fatalf("grid %v: expected %d, got %d", grid, best, got)
		}
	}
}
