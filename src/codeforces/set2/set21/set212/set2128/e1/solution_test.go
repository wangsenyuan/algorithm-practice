package main

import (
	"bufio"
	"fmt"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, vmax int) {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(s))
	var n, k int
	fmt.Fscan(reader, &n, &k)
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	res := solve(k, a)
	if !valid(a, k, res, vmax) {
		t.Fatalf("Sample expect v=%d with a valid subarray, but got %d %d %d", vmax, res.v, res.l, res.r)
	}
}

func valid(a []int, k int, res submedian, vmax int) bool {
	n := len(a)
	if res.v != vmax || res.l < 1 || res.r > n || res.l > res.r {
		return false
	}
	if res.r-res.l+1 < k {
		return false
	}
	return isMedian(a[res.l-1:res.r], res.v)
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
`, 4)
}

func TestSample2(t *testing.T) {
	runSample(t, `5 2
1 2 3 2 1
`, 3)
}

func TestSample3(t *testing.T) {
	runSample(t, `5 3
1 2 3 2 1
`, 2)
}

func TestSample4(t *testing.T) {
	runSample(t, `5 3
1 1 2 5 3
`, 3)
}

func TestSample5(t *testing.T) {
	runSample(t, `1 1
1
`, 1)
}

func TestSample6(t *testing.T) {
	runSample(t, `2 1
2 1
`, 2)
}

func TestSample7(t *testing.T) {
	runSample(t, `4 1
1 2 1 3
`, 3)
}
