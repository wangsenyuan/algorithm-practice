package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect string) {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(s))
	res := drive(reader)
	if res != expect {
		t.Fatalf("Sample expect %s, but got %s", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `5 2
0 0
1 0
0 1
-1 0
0 -1
`, "6")
}

func TestSample2(t *testing.T) {
	runSample(t, `1 1
0 0
`, "Infinity")
}

func TestSample3(t *testing.T) {
	runSample(t, `3 2
0 0
4 -2
6 -4
`, "3")
}
