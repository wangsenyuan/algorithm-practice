package main

import (
	"bufio"
	"fmt"
	"strings"
	"testing"
)

func runSample(t *testing.T, n int, possible bool) {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(fmt.Sprintf("%d\n", n)))
	res := drive(reader)
	if !possible {
		if res != nil {
			t.Fatalf("Sample expect -1, but got %v", res)
		}
		return
	}
	if !lucky(n, res) {
		t.Fatalf("Sample expect a lucky permutation of %d, but got %v", n, res)
	}
}

func lucky(n int, p []int) bool {
	if len(p) != n {
		return false
	}
	seen := make([]bool, n+1)
	for _, v := range p {
		if v < 1 || v > n || seen[v] {
			return false
		}
		seen[v] = true
	}
	for i, v := range p {
		if p[v-1] != n-i {
			return false
		}
	}
	return true
}

func TestSample1(t *testing.T) {
	runSample(t, 1, true)
}

func TestSample2(t *testing.T) {
	runSample(t, 2, false)
}

func TestSample3(t *testing.T) {
	runSample(t, 4, true)
}

func TestSample4(t *testing.T) {
	runSample(t, 5, true)
}

func TestSmallN(t *testing.T) {
	for n := 1; n <= 40; n++ {
		runSample(t, n, n%4 <= 1)
	}
}
