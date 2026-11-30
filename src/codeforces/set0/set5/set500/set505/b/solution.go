package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	for _, ans := range drive(reader) {
		fmt.Fprintln(writer, ans)
	}
}

func drive(reader *bufio.Reader) []int {
	var n, m int
	fmt.Fscan(reader, &n, &m)
	edges := make([][3]int, m)
	for i := range m {
		fmt.Fscan(reader, &edges[i][0], &edges[i][1], &edges[i][2])
	}

	var q int
	fmt.Fscan(reader, &q)
	queries := make([][2]int, q)
	for i := range q {
		fmt.Fscan(reader, &queries[i][0], &queries[i][1])
	}
	return solve(n, edges, queries)
}

func solve(n int, edges [][3]int, queries [][2]int) []int {
	m := len(edges)
	trs := make([]*DSU, m)
	for i := range m {
		trs[i] = NewDSU(n)
	}

	for _, e := range edges {
		u, v, c := e[0]-1, e[1]-1, e[2]-1
		trs[c].Union(u, v)
	}
	ans := make([]int, len(queries))
	for i, cur := range queries {
		u, v := cur[0]-1, cur[1]-1
		for j := range m {
			if trs[j].Find(u) == trs[j].Find(v) {
				ans[i]++
			}
		}
	}
	return ans
}

type DSU struct {
	arr []int
	cnt []int
}

func NewDSU(n int) *DSU {
	d := new(DSU)
	d.arr = make([]int, n)
	d.cnt = make([]int, n)
	for i := 0; i < n; i++ {
		d.arr[i] = i
		d.cnt[i]++
	}
	return d
}

func (d *DSU) Find(u int) int {
	if d.arr[u] != u {
		d.arr[u] = d.Find(d.arr[u])
	}
	return d.arr[u]
}

func (d *DSU) Union(a, b int) bool {
	a = d.Find(a)
	b = d.Find(b)
	if a == b {
		return false
	}
	if d.cnt[a] < d.cnt[b] {
		a, b = b, a
	}
	d.cnt[a] += d.cnt[b]
	d.arr[b] = a
	return true
}
