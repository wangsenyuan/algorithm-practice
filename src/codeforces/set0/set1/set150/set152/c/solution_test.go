package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, input string, expect int) {
	t.Helper()
	res := drive(bufio.NewReader(strings.NewReader(input)))
	if res != expect {
		t.Fatalf("expected %d, got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `2 3
AAB
BAA
`, 4)
}

func TestSample2(t *testing.T) {
	runSample(t, `4 5
ABABA
BCGDG
AAAAA
YABSA
`, 216)
}
