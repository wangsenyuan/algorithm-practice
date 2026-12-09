package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect string) {
	t.Helper()
	res := drive(bufio.NewReader(strings.NewReader(s)))
	if res != expect {
		t.Fatalf("Sample expect %q, but got %q", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `9 3
3 2 4 2 2 4 4 2 4
6 7 12
`, "Alice")
}

func TestSample2(t *testing.T) {
	runSample(t, `10 3
3 2 5 4 2 5 3 4 4 4
10 7 13
`, "Bob")
}

func TestSample3(t *testing.T) {
	runSample(t, `1 5
1
1 2 3 4 5
`, "Alice")
}

func TestSample4(t *testing.T) {
	const L = 840
	var a []int
	for i := 2; i <= L && len(a) < 20; i++ {
		if L%i == 0 {
			a = append(a, i)
		}
	}
	b := make([]int, L-len(a))
	for i := range b {
		b[i] = L
	}
	if got := solve(a, b); got != "Alice" {
		t.Fatalf("Sample expect Alice, but got %s", got)
	}
}
