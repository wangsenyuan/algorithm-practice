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
	runSample(t, `3
1 2 3
`, 0)
}

func TestSample2(t *testing.T) {
	runSample(t, `5
4 1 3 2 5
`, 1)
}

func TestSample3(t *testing.T) {
	runSample(t, `6
4 5 3 6 2 1
`, 3)
}

func TestSample4(t *testing.T) {
	runSample(t, `7
6 5 1 7 4 2 3
`, 3)
}

func TestSample5(t *testing.T) {
	runSample(t, `15
7 4 10 12 9 14 5 3 8 11 1 15 2 13 6
`, 9)
}

func TestSample6(t *testing.T) {
	runSample(t, `6
1 2 5 3 4 6
`, 2)
}
