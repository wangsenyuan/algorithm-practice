package main

import (
	"bufio"
	"fmt"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, possible bool) {
	t.Helper()
	var n, k int
	reader := bufio.NewReader(strings.NewReader(s))
	fmt.Fscan(reader, &n, &k)
	res := drive(bufio.NewReader(strings.NewReader(s)))
	if !possible {
		if res != nil {
			t.Fatalf("Sample expect no order, but got %v", res)
		}
		return
	}
	if !valid(n, k, res) {
		t.Fatalf("Sample n=%d k=%d got invalid order %v", n, k, res)
	}
}

func valid(n int, k int, a []int) bool {
	if len(a) != 2*n {
		return false
	}
	freq := make([]int, n+1)
	for _, v := range a {
		if v < 1 || v > n {
			return false
		}
		freq[v]++
	}
	for v := 1; v <= n; v++ {
		if freq[v] != 2 {
			return false
		}
	}
	return turns(a) == k
}

func turns(a []int) int {
	known := make([]int, len(a)/2+1)
	seen := make([]bool, len(a))
	alive := len(a)
	next := 0
	var cnt int
	firstUnseen := func() int {
		for next < len(a) && seen[next] {
			next++
		}
		i := next
		seen[i] = true
		next++
		return i
	}
	for alive > 0 {
		cnt++
		pair := 0
		for v := 1; v < len(known); v++ {
			if known[v] >= 2 {
				pair = v
				break
			}
		}
		if pair > 0 {
			known[pair] -= 2
			alive -= 2
			continue
		}
		i := firstUnseen()
		x := a[i]
		if known[x] > 0 {
			known[x]--
			alive -= 2
			continue
		}
		j := firstUnseen()
		y := a[j]
		if x == y {
			alive -= 2
			continue
		}
		known[x]++
		known[y]++
	}
	return cnt
}

func TestSample1(t *testing.T) {
	runSample(t, "2 3\n", true)
}

func TestSample2(t *testing.T) {
	runSample(t, "3 4\n", true)
}

func TestSample3(t *testing.T) {
	runSample(t, "3 2\n", false)
}

func TestSample4(t *testing.T) {
	runSample(t, "3 5\n", true)
}

func TestSample5(t *testing.T) {
	runSample(t, "6 10\n", true)
}

func TestSample6(t *testing.T) {
	runSample(t, "6 67\n", false)
}
