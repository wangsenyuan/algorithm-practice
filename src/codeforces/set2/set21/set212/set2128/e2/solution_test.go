package main

import (
	"bufio"
	"fmt"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect []int) {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(s))
	var n, k int
	fmt.Fscan(reader, &n, &k)
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	res := solve(k, a)
	if !valid(a, k, res, expect) {
		t.Fatalf("Sample expect %v, but got %v", expect, res)
	}
}

func valid(a []int, k int, res []submedian, expect []int) bool {
	if len(res) != len(expect) {
		return false
	}
	n := len(a)
	seen := make(map[int]bool, len(res))
	for _, x := range res {
		if seen[x.v] || x.l < 1 || x.r > n || x.l > x.r || x.r-x.l+1 < k {
			return false
		}
		if !isMedian(a[x.l-1:x.r], x.v) {
			return false
		}
		seen[x.v] = true
	}
	for _, v := range expect {
		if !seen[v] {
			return false
		}
	}
	return true
}

func isMedian(b []int, v int) bool {
	need := (len(b) + 1) / 2
	ge, le := 0, 0
	for _, x := range b {
		if x >= v {
			ge++
		}
		if x <= v {
			le++
		}
	}
	return ge >= need && le >= need
}

func TestSample1(t *testing.T) {
	runSample(t, `4 3
4 1 2 4
`, []int{2, 3, 4})
}

func TestSample2(t *testing.T) {
	runSample(t, `5 2
1 2 3 2 1
`, []int{1, 2, 3})
}

func TestSample3(t *testing.T) {
	runSample(t, `5 3
1 2 3 2 1
`, []int{2})
}

func TestSample4(t *testing.T) {
	runSample(t, `5 3
1 1 2 5 3
`, []int{1, 2, 3})
}

func TestSample5(t *testing.T) {
	runSample(t, `1 1
1
`, []int{1})
}

func TestSample6(t *testing.T) {
	runSample(t, `2 1
2 1
`, []int{1, 2})
}

func TestSample7(t *testing.T) {
	runSample(t, `4 1
1 2 1 3
`, []int{1, 2, 3})
}
