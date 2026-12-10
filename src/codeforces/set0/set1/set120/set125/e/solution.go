package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	ids, ok := drive(reader)
	if !ok {
		fmt.Fprintln(writer, -1)
		return
	}
	fmt.Fprintln(writer, len(ids))
	for i, id := range ids {
		if i > 0 {
			fmt.Fprint(writer, " ")
		}
		fmt.Fprint(writer, id)
	}
	fmt.Fprintln(writer)
}

func drive(reader *bufio.Reader) ([]int, bool) {
	var n, m, k int
	fmt.Fscan(reader, &n, &m, &k)
	edges := make([][3]int, m)
	for i := range m {
		fmt.Fscan(reader, &edges[i][0], &edges[i][1], &edges[i][2])
	}
	return solve(n, k, edges)
}

type edge struct {
	u, v, w, id int
}

// 首都边加上同一个惩罚后，修改图最小生成树里首都边条数落在一段连续区间里。
// 二分到区间包含 k 的惩罚：先收下「尽量不选首都边」时仍然会选的那些边，
// 再在修改权相等的边上把首都边补到恰好 k 条。这样得到的树在修改图上仍是最小生成树，
// 原权值等于修改权值减去 k 倍惩罚，因此也是原问题的最优解。
func solve(n, k int, raw [][3]int) ([]int, bool) {
	if n == 1 {
		return []int{}, k == 0
	}
	if k < 0 || k > n-1 {
		return nil, false
	}

	capital := make([]edge, 0)
	normal := make([]edge, 0)
	for i, item := range raw {
		e := edge{u: item[0], v: item[1], w: item[2], id: i + 1}
		if e.u == 1 || e.v == 1 {
			capital = append(capital, e)
			continue
		}
		normal = append(normal, e)
	}
	slices.SortFunc(capital, func(a, b edge) int { return a.w - b.w })
	slices.SortFunc(normal, func(a, b edge) int { return a.w - b.w })

	penalty, ok := searchPenalty(n, k, capital, normal)
	if !ok {
		return nil, false
	}

	chosen, _, ok := kruskal(n, penalty, n-1, true, capital, normal, nil)
	if !ok {
		return nil, false
	}
	mandatory := capitalsAmong(chosen, capital)
	rest, extra, ok := kruskal(n, penalty, k-len(mandatory), false, capital, normal, mandatory)
	if !ok || len(mandatory)+extra != k {
		return nil, false
	}

	ids := make([]int, 0, n-1)
	for _, e := range mandatory {
		ids = append(ids, e.id)
	}
	return append(ids, rest...), true
}

func capitalsAmong(chosen []int, capital []edge) []edge {
	want := make(map[int]bool, len(chosen))
	for _, id := range chosen {
		want[id] = true
	}
	out := make([]edge, 0)
	for _, e := range capital {
		if want[e.id] {
			out = append(out, e)
		}
	}
	return out
}

func searchPenalty(n, k int, capital, normal []edge) (int, bool) {
	lo, hi := -200000, 200000
	for lo <= hi {
		mid := lo + (hi-lo)/2
		_, few, okFew := kruskal(n, mid, n-1, true, capital, normal, nil)
		_, many, okMany := kruskal(n, mid, n-1, false, capital, normal, nil)
		if !okFew || !okMany {
			return 0, false
		}
		if few <= k && k <= many {
			return mid, true
		}
		if few > k {
			lo = mid + 1
			continue
		}
		hi = mid - 1
	}
	return 0, false
}

const absent = 1 << 60

// strict 为真时，只有首都边严格更轻才选，得到最少的首都边。
// room 是还能再选的首都边数量；preset 中的边已经并入并查集，不会再次输出。
func kruskal(n, penalty, room int, strict bool, capital, normal, preset []edge) ([]int, int, bool) {
	parent := make([]int, n+1)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
			return parent[x]
		}
		return x
	}
	unite := func(u, v int) {
		parent[find(u)] = find(v)
	}
	for _, e := range preset {
		unite(e.u, e.v)
	}

	chosen := make([]int, 0, n-1)
	merged := len(preset)
	caps := 0
	i, j := 0, 0
	for merged < n-1 && (i < len(capital) || j < len(normal)) {
		for i < len(capital) && find(capital[i].u) == find(capital[i].v) {
			i++
		}
		for j < len(normal) && find(normal[j].u) == find(normal[j].v) {
			j++
		}
		if i >= len(capital) && j >= len(normal) {
			break
		}
		capKey, normKey := absent, absent
		if i < len(capital) {
			capKey = capital[i].w + penalty
		}
		if j < len(normal) {
			normKey = normal[j].w
		}
		if caps < room && capKey < absent && (capKey < normKey || (!strict && capKey == normKey)) {
			unite(capital[i].u, capital[i].v)
			chosen = append(chosen, capital[i].id)
			caps++
			merged++
			i++
			continue
		}
		if j >= len(normal) {
			break
		}
		unite(normal[j].u, normal[j].v)
		chosen = append(chosen, normal[j].id)
		merged++
		j++
	}
	return chosen, caps, merged == n-1
}
