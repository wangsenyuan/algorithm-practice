package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect int) {
	t.Helper()
	got := drive(bufio.NewReader(strings.NewReader(s)))
	if got != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, got)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `5 10
7 11 2 9 5
`, 2)
}

func TestSample2(t *testing.T) {
	runSample(t, `4 8
2 4 2 3
`, 1)
}

func TestSample3(t *testing.T) {
	runSample(t, `4 11
1 3 3 7
`, 0)
}
