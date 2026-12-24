package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"sort"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	res := drive(reader)
	for i, v := range res {
		if i > 0 {
			fmt.Fprint(writer, " ")
		}
		fmt.Fprint(writer, v)
	}
	fmt.Fprintln(writer)
}

func drive(reader *bufio.Reader) []int {
	var n, k int
	fmt.Fscan(reader, &n, &k)
	p := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &p[i])
	}
	c := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &c[i])
	}
	return solve(k, p, c)
}

func solve(k int, p, c []int) []int {
	type item struct {
		power int
		coins int
		id    int
	}

	n := len(p)
	arr := make([]item, n)
	nums := make([]int, n)
	for i := range n {
		arr[i] = item{
			p[i], c[i], i,
		}
		nums[i] = c[i]
	}
	slices.Sort(nums)
	nums = slices.Compact(nums)
	tr := build(len(nums))

	slices.SortFunc(arr, func(a item, b item) int {
		return a.power - b.power
	})

	ans := make([]int, n)

	for i := 0; i < n; {
		j := i

		w := tr.sumLastK(k)
		for i < n && arr[i].power == arr[j].power {
			ans[arr[i].id] = w + arr[i].coins
			tr.add(sort.SearchInts(nums, arr[i].coins), arr[i].coins)
			i++
		}
	}

	return ans
}

type tree struct {
	sum []int
	cnt []int
	sz  int
}

func build(n int) *tree {
	sum := make([]int, 4*n)
	cnt := make([]int, 4*n)
	return &tree{
		sum, cnt, n,
	}
}

func (tr *tree) add(pos int, v int) {
	var f func(i int, l int, r int)
	f = func(i int, l int, r int) {
		if l+1 == r {
			tr.sum[i] += v
			tr.cnt[i]++
			return
		}
		mid := (l + r) >> 1
		if pos < mid {
			f(i*2, l, mid)
		} else {
			f(i*2+1, mid, r)
		}
		tr.sum[i] = tr.sum[i*2] + tr.sum[i*2+1]
		tr.cnt[i] = tr.cnt[i*2] + tr.cnt[i*2+1]
	}
	f(1, 0, tr.sz)
}

func (tr *tree) sumLastK(k int) int {
	if k == 0 {
		return 0
	}
	var f func(i int, l int, r int, k int) int
	f = func(i int, l int, r int, k int) int {
		if tr.cnt[i] <= k {
			return tr.sum[i]
		}
		if l+1 == r {
			return tr.sum[i] / tr.cnt[i] * k
		}
		mid := (l + r) >> 1
		if tr.cnt[i*2+1] >= k {
			return f(i*2+1, mid, r, k)
		}
		return tr.sum[i*2+1] + f(i*2, l, mid, k-tr.cnt[i*2+1])
	}
	return f(1, 0, tr.sz, k)
}
