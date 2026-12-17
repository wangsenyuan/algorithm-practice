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
		t.Fatalf("Sample expect %q, but got %q", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, "0.2(45)\n", "27/110")
}

func TestSample2(t *testing.T) {
	runSample(t, "0.75(0)\n", "3/4")
}

func TestSample3(t *testing.T) {
	runSample(t, "0.(45)\n", "5/11")
}
