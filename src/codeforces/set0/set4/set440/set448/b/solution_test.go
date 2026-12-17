package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect string) {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(s))
	got := drive(reader)
	if got != expect {
		t.Fatalf("Sample expect %q, but got %q", expect, got)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `automaton
tomat
`, "automaton")
}

func TestSample2(t *testing.T) {
	runSample(t, `array
arary
`, "array")
}

func TestSample3(t *testing.T) {
	runSample(t, `both
hot
`, "both")
}

func TestSample4(t *testing.T) {
	runSample(t, `need
tree
`, "need tree")
}
