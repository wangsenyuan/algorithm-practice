package main

import (
	"bufio"
	"math"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect float64) {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(s))
	got := drive(reader)
	if math.Abs(got-expect) > 1e-6 {
		t.Fatalf("Sample expect %f, but got %f", expect, got)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `2 2
`, 0.6666666666666666)
}

func TestSample2(t *testing.T) {
	runSample(t, `4 4
`, 0.4000000000000000)
}

func TestSample3(t *testing.T) {
	runSample(t, `1 2
`, 1.0000000000000000)
}
