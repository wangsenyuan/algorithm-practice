package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect bool) {
	t.Helper()
	n, k, res := drive(bufio.NewReader(strings.NewReader(s)))

	if len(res) > 0 != expect {
		t.Fatalf("Sample expect %t, but got %d-len result", expect, len(res))
	}
	if !expect {
		return
	}

	if len(res) != k {
		t.Fatalf("Sample expect %d-len resultgot %d-len", k, len(res))
	}

	sum := 0
	for _, v := range res {
		if v <= 0 || v&(v-1) != 0 {
			t.Fatalf("%d is not a positive power of two", v)
		}
		sum += v
	}
	if sum != n {
		t.Fatalf("Expected powers summing to %d, but got %v", n, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `9 4
`, true)
}

func TestSample2(t *testing.T) {
	runSample(t, `8 1
`, true)
}

func TestSample3(t *testing.T) {
	runSample(t, `5 1
`, false)
}

func TestSample4(t *testing.T) {
	runSample(t, `3 7
`, false)
}
