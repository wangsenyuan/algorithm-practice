package main

import (
	"bufio"
	"reflect"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect []int) {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(s))
	res := drive(reader)
	if !reflect.DeepEqual(res, expect) {
		t.Fatalf("Sample expect %v, but got %v", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `4 1
2 4 1 3
`, []int{3, 1, 4, 2})
}

func TestSample2(t *testing.T) {
	runSample(t, `5 5
3 4 5 2 1
`, []int{3, 4, 5, 2, 1})
}

func TestSample3(t *testing.T) {
	runSample(t, `6 18
2 3 5 1 6 4
`, []int{1, 2, 3, 4, 5, 6})
}
