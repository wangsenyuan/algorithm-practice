package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect int64) {
	t.Helper()
	res := drive(bufio.NewReader(strings.NewReader(s)))
	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `4 1
1 4 2 3
`, 9)
}

func TestSample2(t *testing.T) {
	runSample(t, `2 0
2 1
`, 3)
}

func TestSample3(t *testing.T) {
	runSample(t, `10 3
3 7 10 1 9 5 4 8 6 2
`, 37)
}

func brute(k int, p []int) int64 {
	n := len(p)
	var ans int64
	for l := 0; l < n; l++ {
		mn, mx := p[l], p[l]
		for r := l; r < n; r++ {
			if p[r] < mn {
				mn = p[r]
			}
			if p[r] > mx {
				mx = p[r]
			}
			if mx-mn <= r-l+k {
				ans++
			}
		}
	}
	return ans
}

func TestBruteSmall(t *testing.T) {
	var rec func(int, []int, []bool)
	perms := [][]int{}
	rec = func(n int, cur []int, used []bool) {
		if len(cur) == n {
			cp := append([]int(nil), cur...)
			perms = append(perms, cp)
			return
		}
		for v := 1; v <= n; v++ {
			if used[v] {
				continue
			}
			used[v] = true
			rec(n, append(cur, v), used)
			used[v] = false
		}
	}
	for n := 1; n <= 7; n++ {
		perms = perms[:0]
		rec(n, nil, make([]bool, n+1))
		for _, p := range perms {
			for k := 0; k <= 3; k++ {
				got := solve(k, p)
				want := brute(k, p)
				if got != want {
					t.Fatalf("n=%d k=%d p=%v expect %d, got %d", n, k, p, want, got)
				}
			}
		}
	}
}
