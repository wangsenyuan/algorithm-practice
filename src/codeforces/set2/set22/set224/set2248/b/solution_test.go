package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s, expect string) {
	t.Helper()
	got := drive(bufio.NewReader(strings.NewReader(s)))
	if got != expect {
		t.Fatalf("Sample expect %q, but got %q", expect, got)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `2 1
1 3
2
`, "YES")
}

func TestSample2(t *testing.T) {
	runSample(t, `3 2
1 3 5
2 4
`, "NO")
}

func TestSample3(t *testing.T) {
	runSample(t, `4 2
1 3 5 7
4 6
`, "YES")
}

func TestSample4(t *testing.T) {
	runSample(t, `4 2
2 5 8 11
1 10
`, "NO")
}

func TestSample5(t *testing.T) {
	runSample(t, `4 2
1 4 7 9
3 10
`, "NO")
}

func TestSample6(t *testing.T) {
	runSample(t, `5 2
10 1 100 6 4
90 5
`, "YES")
}

func TestSample7(t *testing.T) {
	runSample(t, `6 3
1 4 10 20 30 40
3 15 35
`, "YES")
}

func TestSample8(t *testing.T) {
	runSample(t, `4 2
1 2 3 100
4 5
`, "NO")
}

func TestSample9(t *testing.T) {
	runSample(t, `7 3
1 8 3 30 18 12 25
2 15 28
`, "YES")
}

func TestSample10(t *testing.T) {
	runSample(t, `4 1
1 2 3 5
4
`, "YES")
}

func TestSample11(t *testing.T) {
	runSample(t, `4 2
1 3 5 6
2 4
`, "YES")
}
