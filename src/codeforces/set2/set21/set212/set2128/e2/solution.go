package main

import (
	"bufio"
	"fmt"
	"os"
)

type submedian struct {
	v int
	l int
	r int
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var tc int
	fmt.Fscan(reader, &tc)
	for range tc {
		ans := drive(reader)
		fmt.Fprintln(writer, len(ans))
		for _, x := range ans {
			fmt.Fprintln(writer, x.v, x.l, x.r)
		}
	}
}

func drive(reader *bufio.Reader) []submedian {
	var n, k int
	fmt.Fscan(reader, &n, &k)
	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}
	return solve(k, a)
}

func solve(k int, a []int) []submedian {
	n := len(a)
	v1, l1, r1 := maxSubmedian(k, a)
	b := make([]int, n)
	for i := range n {
		b[i] = n + 1 - a[i]
	}
	vp, l0, r0 := maxSubmedian(k, b)
	v0 := n + 1 - vp

	// 从 v1 的区间挪到 v0 的区间。每步只加减一个元素，相邻两段的中位数集合有交，
	// 所以沿途能覆盖 [v0, v1] 里的每个整数。
	lo := &bag{max: true, cnt: map[int]int{}}
	hi := &bag{cnt: map[int]int{}}
	rebalance := func() {
		for lo.sz > hi.sz+1 {
			x := lo.top()
			lo.del(x)
			hi.push(x)
		}
		for lo.sz < hi.sz {
			x := hi.top()
			hi.del(x)
			lo.push(x)
		}
	}
	add := func(x int) {
		if lo.sz == 0 || x <= lo.top() {
			lo.push(x)
		} else {
			hi.push(x)
		}
		rebalance()
	}
	remove := func(x int) {
		if lo.cnt[x] > 0 {
			lo.del(x)
		} else {
			hi.del(x)
		}
		rebalance()
	}
	// lo 保存较小的 ceil(m/2) 个，中位数是 lo 的最大值到 hi 的最小值之间的每个整数。
	bounds := func() (int, int) {
		low := lo.top()
		if lo.sz > hi.sz {
			return low, low
		}
		return low, hi.top()
	}

	l, r := l1, r1
	for i := l; i <= r; i++ {
		add(a[i-1])
	}
	got := make([]submedian, v1-v0+1)
	cur := v1 + 1
	cover := func() {
		low, high := bounds()
		if low < v0 {
			low = v0
		}
		if high > v1 {
			high = v1
		}
		if low >= cur || low > high {
			return
		}
		for v := low; v < cur && v <= high; v++ {
			got[v-v0] = submedian{v, l, r}
		}
		cur = low
	}
	cover()
	for l > l0 {
		l--
		add(a[l-1])
		cover()
	}
	for r < r0 {
		r++
		add(a[r-1])
		cover()
	}
	for l < l0 {
		remove(a[l-1])
		l++
		cover()
	}
	for r > r0 {
		remove(a[r-1])
		r--
		cover()
	}
	return got
}

func maxSubmedian(k int, a []int) (int, int, int) {
	n := len(a)
	pref := make([]int, n+1)
	check := func(v int) (int, int, bool) {
		for i := 1; i <= n; i++ {
			pref[i] = pref[i-1] - 1
			if a[i-1] >= v {
				pref[i] = pref[i-1] + 1
			}
		}
		minP, minJ := pref[0], 0
		for r := k; r <= n; r++ {
			j := r - k
			if pref[j] < minP {
				minP, minJ = pref[j], j
			}
			if pref[r] >= minP {
				return minJ + 1, r, true
			}
		}
		return 0, 0, false
	}
	lo, hi := 1, n
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if _, _, ok := check(mid); ok {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	l, r, _ := check(lo)
	return lo, l, r
}

// bag 是带懒删除的堆。max 为真时堆顶是最大值。
type bag struct {
	h   []int
	cnt map[int]int
	sz  int
	max bool
}

func (m *bag) push(x int) {
	m.cnt[x]++
	m.sz++
	m.h = append(m.h, x)
	m.up(len(m.h) - 1)
}

func (m *bag) del(x int) {
	m.cnt[x]--
	if m.cnt[x] == 0 {
		delete(m.cnt, x)
	}
	m.sz--
}

func (m *bag) top() int {
	m.prune()
	return m.h[0]
}

func (m *bag) prune() {
	for len(m.h) > 0 && m.cnt[m.h[0]] == 0 {
		last := len(m.h) - 1
		m.h[0] = m.h[last]
		m.h = m.h[:last]
		if last > 0 {
			m.down(0)
		}
	}
}

func (m *bag) better(i int, j int) bool {
	if m.max {
		return m.h[i] > m.h[j]
	}
	return m.h[i] < m.h[j]
}

func (m *bag) up(i int) {
	for i > 0 {
		p := (i - 1) / 2
		if !m.better(i, p) {
			break
		}
		m.h[i], m.h[p] = m.h[p], m.h[i]
		i = p
	}
}

func (m *bag) down(i int) {
	n := len(m.h)
	for {
		best := i
		l := i*2 + 1
		r := l + 1
		if l < n && m.better(l, best) {
			best = l
		}
		if r < n && m.better(r, best) {
			best = r
		}
		if best == i {
			break
		}
		m.h[i], m.h[best] = m.h[best], m.h[i]
		i = best
	}
}
