package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect int64) {
	t.Helper()
	res := drive(bufio.NewReader(strings.NewReader(s)))
	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	// (1, 2), (1, 3), (1, 5), (2, 4)
	runSample(t, `5
`, 4)
}

func TestSample2(t *testing.T) {
	// (1, 2/3/5/7)
	// (2, 4/6/10)
	// (3, 6/9)
	// (5, 10)
	runSample(t, `10
`, 11)
}

func TestSample3(t *testing.T) {
	runSample(t, `34
`, 49)
}

func TestSample4(t *testing.T) {
	runSample(t, `10007
`, 24317)
}
