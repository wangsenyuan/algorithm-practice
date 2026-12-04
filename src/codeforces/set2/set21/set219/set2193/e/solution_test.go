package main

import (
	"bufio"
	"reflect"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect []int) {
	t.Helper()
	got := drive(bufio.NewReader(strings.NewReader(s)))
	if !reflect.DeepEqual(got, expect) {
		t.Fatalf("Sample expect %v, but got %v", expect, got)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `8
3 2 2 3 7 3 6 7
`, []int{-1, 1, 1, 2, -1, 1, 1, 3})
}

func TestSample2(t *testing.T) {
	runSample(t, `5
1 2 3 4 5
`, []int{1, 1, 1, 1, 1})
}

func TestSample3(t *testing.T) {
	runSample(t, `3
1 1 1
`, []int{1, -1, -1})
}

func TestSample4(t *testing.T) {
	runSample(t, `10
2 1 2 1 3 5 5 7 7 7
`, []int{1, 1, 1, 2, 1, 2, 1, 3, 2, 2})
}

func TestSample5(t *testing.T) {
	runSample(t, `4
1 1 2 2
`, []int{1, 1, -1, 2})
}

func TestSample6(t *testing.T) {
	runSample(t, `1
1
`, []int{1})
}
