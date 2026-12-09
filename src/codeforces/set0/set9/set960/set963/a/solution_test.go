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
	runSample(t, `2 2 3 3
+-+
`, 7)
}

func TestSample2(t *testing.T) {
	runSample(t, `4 1 5 1
-
`, 999999228)
}

func TestSample3(t *testing.T) {
	// b ≡ -a，k 是偶数，所以 q = (-1)^k ≡ 1，但 a ≠ b。
	runSample(t, `3 1 1000000008 2
+-
`, 4)
}
