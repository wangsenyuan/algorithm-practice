package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect int) {
	t.Helper()
	res := drive(bufio.NewReader(strings.NewReader(s)))
	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `4 4
1 2 -10 3
1 3 1 -10
2 4 -10 -1
3 4 0 -3
`, 4)
}

func TestSample2(t *testing.T) {
	runSample(t, `2 1
1 2 5 5
`, 2)
}

func TestSample3(t *testing.T) {
	runSample(t, `2 1
1 2 5 -5
`, 0)
}

func TestSample4(t *testing.T) {
	runSample(t, `3 3
1 2 1 -100
2 3 1 -100
3 1 1 -100
`, 3)
}
