package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s, expect string) {
	t.Helper()
	got := drive(bufio.NewReader(strings.NewReader(s)))
	if got != expect {
		t.Fatalf("Sample expect %q, but got %q", expect, got)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `4
1 1 1 1
`, "Yes")
}

func TestSample2(t *testing.T) {
	runSample(t, `3
2 2 2
`, "No")
}

func TestSample3(t *testing.T) {
	runSample(t, `5
2 4 3 2 4
`, "Yes")
}

func TestSample4(t *testing.T) {
	runSample(t, `8
6 3 1 1 5 1 2 6
`, "No")
}

func TestSample5(t *testing.T) {
	runSample(t, `1
1000000000
`, "No")
}
