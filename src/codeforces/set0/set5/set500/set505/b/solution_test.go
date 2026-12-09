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
	runSample(t, `4 5
1 2 1
1 2 2
2 3 1
2 3 3
2 4 3
3
1 2
3 4
1 4
`, []int{2, 1, 0})
}

func TestSample2(t *testing.T) {
	runSample(t, `5 7
1 5 1
2 5 1
3 5 1
4 5 1
1 2 2
2 3 2
3 4 2
5
1 5
5 1
2 5
1 5
1 4
`, []int{1, 1, 1, 1, 2})
}
