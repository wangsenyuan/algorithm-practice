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
	runSample(t, `1
`, 2)
}

func TestSample2(t *testing.T) {
	runSample(t, `3
`, 4)
}

func TestSample3(t *testing.T) {
	runSample(t, `1000
`, 1167)
}
