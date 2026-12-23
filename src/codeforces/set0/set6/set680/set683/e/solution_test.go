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
	runSample(t, `4
2 0 1 0
`, []int{2, 4, 1, 3})
}

func TestSample2(t *testing.T) {
	runSample(t, `6
2 2 0 1 1 0
`, []int{3, 6, 1, 2, 4, 5})
}
