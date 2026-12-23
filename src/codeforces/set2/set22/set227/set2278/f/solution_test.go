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
	runSample(t, `3 1
`, 3)
}

func TestSample2(t *testing.T) {
	runSample(t, `3 2
`, 1)
}

func TestSample3(t *testing.T) {
	runSample(t, `6 7
`, 60)
}

func TestSample4(t *testing.T) {
	runSample(t, `41 67
`, 972763487)
}

func TestSample5(t *testing.T) {
	runSample(t, `998 244
`, 288208692)
}

func TestSample6(t *testing.T) {
	runSample(t, `353 420
`, 566410295)
}
