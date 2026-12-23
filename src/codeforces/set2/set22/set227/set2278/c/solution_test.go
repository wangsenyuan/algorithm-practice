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
	runSample(t, `4
1 2 3 4
`, 9)
}

func TestSample2(t *testing.T) {
	runSample(t, `5
1 1 1 1 1
`, -1)
}

func TestSample3(t *testing.T) {
	runSample(t, `2
6 7
`, 12)
}

func TestSample4(t *testing.T) {
	runSample(t, `3
1 1 2
`, 2)
}

func TestSample5(t *testing.T) {
	runSample(t, `3
2 1 2
`, 3)
}
