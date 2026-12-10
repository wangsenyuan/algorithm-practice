package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, input string, expect int64) {
	t.Helper()
	res := drive(bufio.NewReader(strings.NewReader(input)))
	if res != expect {
		t.Fatalf("expected %d, got %d", expect, res)
	}
}

func TestSample1(t *testing.T) { runSample(t, "5 2 5\n", 10) }
func TestSample2(t *testing.T) { runSample(t, "4 3 5\n", 3) }
