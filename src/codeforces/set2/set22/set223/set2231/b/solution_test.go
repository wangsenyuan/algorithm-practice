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
	runSample(t, `4
1 2 3 4
`, "YES")
}

func TestSample2(t *testing.T) {
	runSample(t, `5
10 5 9 4 4
`, "NO")
}

func TestSample3(t *testing.T) {
	runSample(t, `7
8 3 9 4 10 5 11
`, "YES")
}

func TestSample4(t *testing.T) {
	runSample(t, `6
5 3 10 5 9 7
`, "NO")
}

func TestSample5(t *testing.T) {
	runSample(t, `3
2 1 1
`, "YES")
}

func TestSample6(t *testing.T) {
	runSample(t, `5
2 1 1 2 1
`, "YES")
}

func TestSample7(t *testing.T) {
	runSample(t, `3
3 1 2
`, "YES")
}

func TestSample8(t *testing.T) {
	runSample(t, `5
2 1 2 3 1
`, "NO")
}
