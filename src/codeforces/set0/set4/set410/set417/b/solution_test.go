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
		t.Fatalf("Sample expect %s, but got %s", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `2
0 1
1 1
`, "YES")
}

func TestSample2(t *testing.T) {
	runSample(t, `4
0 1
1 2
1 1
0 2
`, "NO")
}

func TestSample3(t *testing.T) {
	runSample(t, `4
0 1
1 1
0 1
0 2
`, "YES")
}
