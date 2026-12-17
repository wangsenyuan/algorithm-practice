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
	runSample(t, `5
5 2 1 3 4
`, 2)
}

func TestSample2(t *testing.T) {
	runSample(t, `3
1 2 3
`, 0)
}

func TestSample3(t *testing.T) {
	runSample(t, `4
4 3 2 1
`, 3)
}

func TestSample4(t *testing.T) {
	runSample(t, `5
1 2 5 3 4
`, 3)
}

func TestSample5(t *testing.T) {
	runSample(t, `10
10 5 9 4 1 8 3 7 2 6
`, 8)
}

func TestSample6(t *testing.T) {
	runSample(t, `5
3 5 1 2 4
`, 2)
}
