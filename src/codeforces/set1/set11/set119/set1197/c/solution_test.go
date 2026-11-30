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
	// 16 - 4 + 23 - 23 + 42 - 42
	// -4 - (23 - 16) - (42 - 23) + 42
	runSample(t, `6 3
4 8 15 16 23 42
`, 12)
}

func TestSample2(t *testing.T) {
	runSample(t, `4 4
1 3 3 7
`, 0)
}
