package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println(drive(reader))
}

func drive(reader *bufio.Reader) int {
	var m int
	fmt.Fscan(reader, &m)
	cubes := make([][2]int, m)
	for i := range m {
		fmt.Fscan(reader, &cubes[i][0], &cubes[i][1])
	}
	return solve(cubes)
}

const mod int = 1e9 + 9

func mul(a, b int) int {
	return (a * b) % mod
}

func add(a, b int) int {
	return (a + b) % mod
}

func solve(cubes [][2]int) int {
	m := len(cubes)
	pws := make([]int, m)
	pws[0] = 1
	for i := 1; i < m; i++ {
		pws[i] = mul(pws[i-1], m)
	}
	// y < m
	type item struct {
		id int
		x  int
	}

	layers := make([][]item, m)

	for i, cube := range cubes {
		x, y := cube[0], cube[1]
		layers[y] = append(layers[y], item{id: i, x: x})
	}

	for _, cur := range layers {
		slices.SortFunc(cur, func(a, b item) int {
			return a.x - b.x
		})
	}

	// below[u] 是托住 u 的积木，above[u] 是压在 u 上的积木。
	// cnt[u] 是 u 脚下还在的支撑数。u 可拆，当且仅当每块还在的上方积木都不只靠它。
	below := make([][]int, m)
	above := make([][]int, m)
	cnt := make([]int, m)

	for y := m - 1; y > 0; y-- {
		next := layers[y-1]
		for _, cur := range layers[y] {
			for len(next) > 0 && next[0].x+1 < cur.x {
				next = next[1:]
			}
			for i := 0; i < len(next) && next[i].x <= cur.x+1; i++ {
				below[cur.id] = append(below[cur.id], next[i].id)
				above[next[i].id] = append(above[next[i].id], cur.id)
				cnt[cur.id]++
			}
		}
	}

	tr := build(m)
	removed := make([]bool, m)
	inSet := make([]bool, m)
	free := func(u int) bool {
		if removed[u] {
			return false
		}
		for _, v := range above[u] {
			if removed[v] {
				continue
			}
			if cnt[v] == 1 {
				return false
			}
		}
		return true
	}
	allow := func(u int) {
		if removed[u] || inSet[u] || !free(u) {
			return
		}
		inSet[u] = true
		tr.set(u, true)
	}
	block := func(u int) {
		if !inSet[u] {
			return
		}
		inSet[u] = false
		tr.set(u, false)
	}
	for i := range m {
		allow(i)
	}

	var ans int
	for steps := range m {
		top := tr[1]
		var todo int
		if steps%2 == 0 {
			todo = top.maxValue
		} else {
			todo = top.minValue
		}
		ans = add(ans, mul(todo, pws[m-1-steps]))
		block(todo)
		removed[todo] = true
		for _, u := range above[todo] {
			if removed[u] {
				continue
			}
			cnt[u]--
			if cnt[u] != 1 {
				continue
			}
			for _, w := range below[u] {
				if !removed[w] {
					block(w)
					break
				}
			}
		}
		for _, v := range below[todo] {
			allow(v)
		}
	}

	return ans
}

type node struct {
	minValue int
	maxValue int
}

func merge(a node, b node) node {
	return node{
		minValue: min(a.minValue, b.minValue),
		maxValue: max(a.maxValue, b.maxValue),
	}
}

type tree []node

func build(n int) tree {
	tr := make(tree, 4*n)
	for i := range tr {
		tr[i] = node{
			minValue: 1e9,
			maxValue: -1e9,
		}
	}
	return tr
}

func (tr tree) set(pos int, v bool) {
	var f func(int, int, int)
	f = func(i int, l int, r int) {
		if l+1 == r {
			if v {
				tr[i].minValue = pos
				tr[i].maxValue = pos
			} else {
				tr[i].minValue = 1e9
				tr[i].maxValue = -1e9
			}
			return
		}
		mid := (l + r) / 2
		if pos < mid {
			f(i*2, l, mid)
		} else {
			f(i*2+1, mid, r)
		}
		tr[i] = merge(tr[i*2], tr[i*2+1])
	}
	n := len(tr) / 4
	f(1, 0, n)
}
