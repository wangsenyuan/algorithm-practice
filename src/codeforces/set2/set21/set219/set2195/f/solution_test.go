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
	runSample(t, `4
1 2 -1
-3 0 -3
-1 4 -5
1 2 -4
`, []int{3, 2, 3, 3})
}

func TestSample2(t *testing.T) {
	runSample(t, `5
3 0 0
1 0 -5
-3 0 0
-1 0 10
1 0 -10
`, []int{3, 3, 2, 2, 3})
}

func TestSample3(t *testing.T) {
	runSample(t, `5
884 -667 497
680 -973 213
23 -548 -412
826 359 -333
773 212 218
`, []int{3, 3, 3, 1, 2})
}
