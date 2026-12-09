package main

import (
	"bufio"
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string) {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(s))
	var n int
	fmt.Fscan(reader, &n)
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	res := drive(bufio.NewReader(strings.NewReader(s)))
	if !valid(a, res) {
		t.Fatalf("Sample %v got invalid split %v", a, res)
	}
}

func valid(a []int, groups [][]int) bool {
	n := len(a)
	if len(groups) != cycleCount(a) {
		return false
	}
	seen := make([]bool, n)
	arr := append([]int(nil), a...)
	for _, g := range groups {
		if len(g) == 0 {
			return false
		}
		pos := make([]int, len(g))
		vals := make([]int, len(g))
		for i, idx := range g {
			if idx < 1 || idx > n || seen[idx-1] {
				return false
			}
			seen[idx-1] = true
			pos[i] = idx - 1
			vals[i] = a[idx-1]
		}
		slices.Sort(pos)
		slices.Sort(vals)
		for i := range pos {
			arr[pos[i]] = vals[i]
		}
	}
	for _, ok := range seen {
		if !ok {
			return false
		}
	}
	return slices.IsSorted(arr)
}

func cycleCount(a []int) int {
	n := len(a)
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(i, j int) int {
		return cmp.Compare(a[i], a[j])
	})
	to := make([]int, n)
	for rank, i := range order {
		to[i] = rank
	}
	seen := make([]bool, n)
	var cnt int
	for i := range n {
		if seen[i] {
			continue
		}
		cnt++
		for j := i; !seen[j]; j = to[j] {
			seen[j] = true
		}
	}
	return cnt
}

func TestSample1(t *testing.T) {
	runSample(t, `6
3 2 1 6 5 4
`)
}

func TestSample2(t *testing.T) {
	runSample(t, `6
83 -75 -49 11 37 62
`)
}
