package main

import (
	"bufio"
	"reflect"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect []int) {
	t.Helper()
	res := drive(bufio.NewReader(strings.NewReader(s)))
	if !reflect.DeepEqual(res, expect) {
		t.Fatalf("Sample expect %v, but got %v", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `4 2
4 5 9 7
1 2 11 33
`, []int{1, 3, 46, 36})
}

func TestSample2(t *testing.T) {
	runSample(t, `5 1
1 2 3 4 5
1 2 3 4 5
`, []int{1, 3, 5, 7, 9})
}

func TestSample3(t *testing.T) {
	runSample(t, `1 0
2
3
`, []int{3})
}

func TestSample4(t *testing.T) {
	runSample(t, `7 2
	2 4 6 7 8 9 10
	10 8 4 8 4 5 9
`, []int{10, 18, 22, 26, 22, 23, 27})
}
