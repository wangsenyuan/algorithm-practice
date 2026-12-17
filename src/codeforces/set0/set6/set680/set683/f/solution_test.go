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
	runSample(t, "  hello ,i AM veRy GooD.Boris\n", "Hello, i am very good. Boris")
}

func TestSample2(t *testing.T) {
	runSample(t, "       a. b,   C  .   \n", "A. B, c.")
}
