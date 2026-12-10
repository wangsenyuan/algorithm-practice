package main

import (
	"bufio"
	"math/rand/v2"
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
	runSample(t, `3
2 1
1 0
0 1
`, 19)
}

func TestSample2(t *testing.T) {
	runSample(t, `5
0 0
0 1
0 2
0 3
0 4
`, 2930)
}

func TestTwoSupports(t *testing.T) {
	// 0 同时靠 2 和 1。三块都能拆，最优顺序是 2、0、1。
	runEdges(t, [][2]int{{1, 1}, {2, 0}, {0, 0}}, 19)
}

func TestRandomStable(t *testing.T) {
	rng := rand.New(rand.NewPCG(520, 4))
	for range 100 {
		m := 2 + rng.IntN(7)
		cubes := randomStable(rng, m)
		got := solve(cubes)
		want := play(cubes)
		if got != want {
			t.Fatalf("cubes %v got %d want %d", cubes, got, want)
		}
	}
}

func runEdges(t *testing.T, cubes [][2]int, expect int) {
	t.Helper()
	got := solve(cubes)
	if got != expect {
		t.Fatalf("cubes %v got %d want %d", cubes, got, expect)
	}
}

func randomStable(rng *rand.Rand, m int) [][2]int {
	cubes := make([][2]int, 0, m)
	used := map[[2]int]bool{{}: true}
	cubes = append(cubes, [2]int{0, 0})
	for len(cubes) < m {
		base := cubes[rng.IntN(len(cubes))]
		shift := []int{-1, 0, 1}
		rng.Shuffle(len(shift), func(i, j int) {
			shift[i], shift[j] = shift[j], shift[i]
		})
		for _, dx := range shift {
			nxt := [2]int{base[0] + dx, base[1] + 1}
			if used[nxt] {
				continue
			}
			used[nxt] = true
			cubes = append(cubes, nxt)
			break
		}
	}
	return cubes
}

func play(cubes [][2]int) int {
	m := len(cubes)
	at := make(map[[2]int]int, m)
	for i, cube := range cubes {
		at[cube] = i
	}
	alive := make([]bool, m)
	for i := range alive {
		alive[i] = true
	}
	supports := func(id int) int {
		cube := cubes[id]
		total := 0
		for _, dx := range []int{-1, 0, 1} {
			j, ok := at[[2]int{cube[0] + dx, cube[1] - 1}]
			if ok && alive[j] {
				total++
			}
		}
		return total
	}
	canRemove := func(id int) bool {
		if !alive[id] {
			return false
		}
		cube := cubes[id]
		for _, dx := range []int{-1, 0, 1} {
			j, ok := at[[2]int{cube[0] + dx, cube[1] + 1}]
			if ok && alive[j] && supports(j) == 1 {
				return false
			}
		}
		return true
	}
	ans := 0
	for step := range m {
		pick := -1
		for i := range m {
			if !canRemove(i) {
				continue
			}
			if pick < 0 || (step%2 == 0 && i > pick) || (step%2 == 1 && i < pick) {
				pick = i
			}
		}
		ans = (ans*m + pick) % (1e9 + 9)
		alive[pick] = false
	}
	return ans
}

func TestSample3(t *testing.T) {
	runSample(t, `10
-1 2
-3 0
5 5
4 4
-2 1
1 1
3 3
2 2
0 0
-1000000000 0
`, 41236677)
}
