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
	runSample(t, `3 2
1 3 5
`, 5)
}

func TestSample2(t *testing.T) {
	runSample(t, `5 5
1 2 1 1 1
`, 3)
}

func TestSample3(t *testing.T) {
	runSample(t, `7 7
4 1 2 4 3 4 4
`, 5)
}
