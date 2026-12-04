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
	runSample(t, `1
0

0

1

0
`, 1)
}

func TestSample2(t *testing.T) {
	runSample(t, `3
101
010
101

101
000
101

010
101
011

010
101
010
`, 2)
}
