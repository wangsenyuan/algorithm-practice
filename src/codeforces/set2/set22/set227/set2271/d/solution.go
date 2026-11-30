package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var tc int
	fmt.Fscan(reader, &tc)
	for range tc {
		fmt.Fprintln(writer, drive(reader))
	}
}

func drive(reader *bufio.Reader) int64 {
	var n, m, k int
	fmt.Fscan(reader, &n, &m, &k)
	intervals := make([][2]int64, n)
	for i := range n {
		fmt.Fscan(reader, &intervals[i][0], &intervals[i][1])
	}
	return solve(n, m, k, intervals)
}

func solve(n, m, k int, intervals [][2]int64) int64 {
	maxRight := intervals[len(intervals)-1][1]
	if k == 0 {
		return maxRight + 1
	}

	window := int64(m)
	startLimit := maxRight + 1
	bounds := make([]int64, 0, 4*n+2)
	addBound := func(p int64) {
		if 1 <= p && p <= startLimit {
			bounds = append(bounds, p)
		}
	}
	addBound(1)
	addBound(startLimit)
	for _, cur := range intervals {
		addBound(cur[0])
		addBound(cur[1] + 1)
		addBound(cur[0] - window)
		addBound(cur[1] + 1 - window)
	}

	sort.Slice(bounds, func(i, j int) bool {
		return bounds[i] < bounds[j]
	})
	unique := bounds[:0]
	for _, p := range bounds {
		if len(unique) == 0 || unique[len(unique)-1] != p {
			unique = append(unique, p)
		}
	}

	var infectedInFirstWindow int64
	for _, cur := range intervals {
		left := max(cur[0], int64(1))
		right := min(cur[1], window)
		if left <= right {
			infectedInFirstWindow += right - left + 1
		}
	}

	f := infectedInFirstWindow
	for i := 0; i+1 < len(unique); i++ {
		left, right := unique[i], unique[i+1]
		delta := 0
		if isInfected(left+window, intervals) {
			delta++
		}
		if isInfected(left, intervals) {
			delta--
		}

		if delta == 0 {
			if f == int64(k) {
				return left
			}
		} else {
			offset := int64(k) - f
			if delta < 0 {
				offset = f - int64(k)
			}
			if 0 <= offset && offset < right-left {
				return left + offset
			}
		}

		f += int64(delta) * (right - left)
	}

	return -1
}

func isInfected(pos int64, intervals [][2]int64) bool {
	i := sort.Search(len(intervals), func(i int) bool {
		return intervals[i][1] >= pos
	})
	return i < len(intervals) && intervals[i][0] <= pos
}
