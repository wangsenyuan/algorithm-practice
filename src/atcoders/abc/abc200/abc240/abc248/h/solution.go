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

	fmt.Fprintln(writer, drive(reader))
}

func drive(reader *bufio.Reader) int64 {
	var n, k int
	fmt.Fscan(reader, &n, &k)
	p := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &p[i])
	}
	return solve(k, p)
}

func solve(k int, p []int) int64 {
	n := len(p)
	st := newSegTree(n, k+1)
	var ans int64
	var maxStack, minStack []int
	for r := 0; r < n; r++ {
		if r > 0 {
			st.add(0, r-1, -1)
			for len(maxStack) > 0 && p[maxStack[len(maxStack)-1]] < p[r] {
				x := maxStack[len(maxStack)-1]
				maxStack = maxStack[:len(maxStack)-1]
				left := 0
				if len(maxStack) > 0 {
					left = maxStack[len(maxStack)-1] + 1
				}
				st.add(left, x, p[r]-p[x])
			}
			for len(minStack) > 0 && p[minStack[len(minStack)-1]] > p[r] {
				x := minStack[len(minStack)-1]
				minStack = minStack[:len(minStack)-1]
				left := 0
				if len(minStack) > 0 {
					left = minStack[len(minStack)-1] + 1
				}
				st.add(left, x, p[x]-p[r])
			}
		}
		maxStack = append(maxStack, r)
		minStack = append(minStack, r)
		st.set(r, 0)
		ans += int64(st.countLE(0, r, k))
	}
	return ans
}

const segInf = 1_000_000_000

type candidate struct {
	val int
	cnt int
}

type segTree struct {
	n     int
	limit int
	lazy  []int
	best  [][]candidate
}

func newSegTree(n, limit int) *segTree {
	st := &segTree{
		n:     n,
		limit: limit,
		lazy:  make([]int, 4*n),
		best:  make([][]candidate, 4*n),
	}
	st.build(1, 0, n-1)
	return st
}

func (st *segTree) build(node, l, r int) {
	if l == r {
		st.best[node] = []candidate{{segInf, 1}}
		return
	}
	mid := (l + r) / 2
	st.build(node*2, l, mid)
	st.build(node*2+1, mid+1, r)
	st.best[node] = st.merge(st.best[node*2], st.best[node*2+1])
}

func (st *segTree) merge(a, b []candidate) []candidate {
	out := make([]candidate, 0, st.limit)
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		takeA := j == len(b) || (i < len(a) && a[i].val <= b[j].val)
		var cur candidate
		if takeA {
			cur = a[i]
			i++
		} else {
			cur = b[j]
			j++
		}
		if len(out) > 0 && out[len(out)-1].val == cur.val {
			out[len(out)-1].cnt += cur.cnt
			continue
		}
		if len(out) == st.limit {
			break
		}
		out = append(out, cur)
	}
	return out
}

func (st *segTree) apply(node, delta int) {
	st.lazy[node] += delta
	for i := range st.best[node] {
		st.best[node][i].val += delta
	}
}

func (st *segTree) push(node int) {
	if st.lazy[node] == 0 {
		return
	}
	st.apply(node*2, st.lazy[node])
	st.apply(node*2+1, st.lazy[node])
	st.lazy[node] = 0
}

func (st *segTree) add(l, r, delta int) {
	if l > r {
		return
	}
	st.addRange(1, 0, st.n-1, l, r, delta)
}

func (st *segTree) addRange(node, l, r, ql, qr, delta int) {
	if ql <= l && r <= qr {
		st.apply(node, delta)
		return
	}
	st.push(node)
	mid := (l + r) / 2
	if ql <= mid {
		st.addRange(node*2, l, mid, ql, qr, delta)
	}
	if qr > mid {
		st.addRange(node*2+1, mid+1, r, ql, qr, delta)
	}
	st.best[node] = st.merge(st.best[node*2], st.best[node*2+1])
}

func (st *segTree) set(pos, val int) {
	st.setPoint(1, 0, st.n-1, pos, val)
}

func (st *segTree) setPoint(node, l, r, pos, val int) {
	if l == r {
		st.lazy[node] = 0
		st.best[node] = []candidate{{val, 1}}
		return
	}
	st.push(node)
	mid := (l + r) / 2
	if pos <= mid {
		st.setPoint(node*2, l, mid, pos, val)
	} else {
		st.setPoint(node*2+1, mid+1, r, pos, val)
	}
	st.best[node] = st.merge(st.best[node*2], st.best[node*2+1])
}

func (st *segTree) countLE(l, r, limit int) int {
	got := st.query(1, 0, st.n-1, l, r)
	cnt := 0
	for _, cur := range got {
		if cur.val <= limit {
			cnt += cur.cnt
		}
	}
	return cnt
}

func (st *segTree) query(node, l, r, ql, qr int) []candidate {
	if ql <= l && r <= qr {
		return st.best[node]
	}
	st.push(node)
	mid := (l + r) / 2
	if qr <= mid {
		return st.query(node*2, l, mid, ql, qr)
	}
	if ql > mid {
		return st.query(node*2+1, mid+1, r, ql, qr)
	}
	return st.merge(st.query(node*2, l, mid, ql, qr), st.query(node*2+1, mid+1, r, ql, qr))
}
