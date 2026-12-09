package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expectK int) {
	t.Helper()
	got := drive(bufio.NewReader(strings.NewReader(s)))
	if expectK == -1 {
		if got != -1 {
			t.Fatalf("Sample expect no solution, but got %d", got)
		}
		return
	}

	reader := bufio.NewReader(strings.NewReader(s))
	var n, m, k int
	fmt.Fscan(reader, &n, &m, &k)
	if k != expectK {
		t.Fatalf("test setup expected k=%d, input has k=%d", expectK, k)
	}
	intervals := make([][2]int64, n)
	for i := range n {
		fmt.Fscan(reader, &intervals[i][0], &intervals[i][1])
	}
	if got < 1 || got > 1e18 {
		t.Fatalf("invalid starting position %d", got)
	}

	var infected int64
	right := got + int64(m) - 1
	for _, interval := range intervals {
		left := max(got, interval[0])
		end := min(right, interval[1])
		if left <= end {
			infected += end - left + 1
		}
	}
	if infected != int64(k) {
		t.Fatalf("expected %d infected people at start %d, got %d", k, got, infected)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `1 5 5
7 11
`, 5)
}

func TestSample2(t *testing.T) {
	runSample(t, `2 4 3
1 2
5 6
`, -1)
}

func TestSample3(t *testing.T) {
	runSample(t, `3 5 4
1 3
5 6
8 8
`, 4)
}

func TestSample4(t *testing.T) {
	runSample(t, `1 3 2
10 12
`, 2)
}

func TestSample5(t *testing.T) {
	runSample(t, `3 6 0
1 1
4 5
10 12
`, 0)
}

func TestSample6(t *testing.T) {
	runSample(t, `1 1000000000 1
1000000000000000 1000000000000000
`, 1)
}

func TestRandomSmallCases(t *testing.T) {
	rng := rand.New(rand.NewSource(2271))
	for iteration := 0; iteration < 200; iteration++ {
		n := rng.Intn(8) + 1
		m := rng.Intn(12) + 1
		intervals := make([][2]int64, n)
		next := int64(1)
		for i := range n {
			left := next + int64(rng.Intn(4))
			right := left + int64(rng.Intn(4))
			intervals[i] = [2]int64{left, right}
			next = right + 2
		}

		for k := 0; k <= m; k++ {
			got := solve(n, m, k, intervals)
			var witness int64
			for s := int64(1); s <= intervals[n-1][1]+1; s++ {
				var count int64
				for _, interval := range intervals {
					left := max(s, interval[0])
					right := min(s+int64(m)-1, interval[1])
					if left <= right {
						count += right - left + 1
					}
				}
				if count == int64(k) {
					witness = s
					break
				}
			}
			if (got == -1) != (witness == 0) {
				t.Fatalf("iteration %d, k=%d: got %d, brute witness %d", iteration, k, got, witness)
			}
			if got != -1 {
				var count int64
				for _, interval := range intervals {
					left := max(got, interval[0])
					right := min(got+int64(m)-1, interval[1])
					if left <= right {
						count += right - left + 1
					}
				}
				if count != int64(k) {
					t.Fatalf("iteration %d, k=%d: returned start %d with count %d", iteration, k, got, count)
				}
			}
		}
	}
}
