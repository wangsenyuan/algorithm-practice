package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect string) {
	t.Helper()
	res := drive(bufio.NewReader(strings.NewReader(s)))
	if res != expect {
		t.Fatalf("Sample expect %s, but got %s", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `12 30 45 3 11
`, "NO")
}

func TestSample2(t *testing.T) {
	runSample(t, `12 0 1 12 1
`, "YES")
}

func TestSample3(t *testing.T) {
	runSample(t, `3 47 0 4 9
`, "YES")
}
