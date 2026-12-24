package main

import (
	"bufio"
	"strings"
	"testing"
)

func ways(n int, d []int) int {
	dp := make([]int, n+1)
	dp[0] = 1
	for _, coin := range d {
		if coin <= 0 {
			continue
		}
		for x := coin; x <= n; x++ {
			dp[x] += dp[x-coin]
		}
	}
	return dp[n]
}

func runSample(t *testing.T, s string, expect int) {
	t.Helper()
	n, d := drive(bufio.NewReader(strings.NewReader(s)))
	if n < 1 || n > 1_000_000 || len(d) < 1 || len(d) > 10 {
		t.Fatalf("Sample expect a valid test with %d ways, but got N=%d M=%d", expect, n, len(d))
	}
	seen := make(map[int]bool, len(d))
	for _, coin := range d {
		if coin < 1 || coin > 1_000_000 || seen[coin] {
			t.Fatalf("Sample expect distinct denominations in [1, 1e6], but got %v", d)
		}
		seen[coin] = true
	}
	if got := ways(n, d); got != expect {
		t.Fatalf("Sample expect %d ways, but N=%d denominations %v give %d", expect, n, d, got)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `18
`, 18)
}

func TestSample2(t *testing.T) {
	runSample(t, `3
`, 3)
}

func TestSample3(t *testing.T) {
	runSample(t, `314
`, 314)
}
