package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect int) {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(s))
	res := drive(reader)
	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `4 0 0
1 1
2 2
2 0
-1 -1
`, 2)
}

func TestSample2(t *testing.T) {
	runSample(t, `2 1 2
1 1
1 0
`, 1)
}
