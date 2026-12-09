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
	runSample(t, `6 1
`, 3)
}

func TestSample2(t *testing.T) {
	runSample(t, `6 2
`, 875000008)
}

func TestSample3(t *testing.T) {
	runSample(t, `60 5
`, 237178099)
}
