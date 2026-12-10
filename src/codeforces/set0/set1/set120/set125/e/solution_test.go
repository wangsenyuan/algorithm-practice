package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expectWeight, expectCaps int) {
	t.Helper()
	ids, ok := drive(bufio.NewReader(strings.NewReader(s)))
	if !ok {
		t.Fatalf("expected a tree of weight %d, got no solution", expectWeight)
	}
	n, _, edges := readCase(s)
	weight, caps, tree := inspect(n, edges, ids)
	if !tree || weight != expectWeight || caps != expectCaps {
		t.Fatalf("got ids %v weight %d caps %d tree %v, want weight %d caps %d", ids, weight, caps, tree, expectWeight, expectCaps)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `4 5 2
1 2 1
2 3 1
3 4 1
1 3 3
1 4 2
`, 4, 2)
}

func TestDisconnected(t *testing.T) {
	_, ok := solve(3, 1, [][3]int{{1, 2, 5}})
	if ok {
		t.Fatal("disconnected graph should be impossible")
	}
}

func TestTooFewCapitalEdges(t *testing.T) {
	_, ok := solve(4, 2, [][3]int{{1, 2, 1}, {2, 3, 1}})
	if ok {
		t.Fatal("only one capital edge cannot make degree 2")
	}
}

func TestDegreeZero(t *testing.T) {
	_, ok := solve(3, 0, [][3]int{{1, 2, 1}, {2, 3, 1}, {1, 3, 1}})
	if ok {
		t.Fatal("n > 1 cannot have degree 0 at the capital")
	}
}

func TestSingleVertex(t *testing.T) {
	ids, ok := solve(1, 0, nil)
	if !ok || len(ids) != 0 {
		t.Fatalf("single vertex want empty tree, got %v %v", ids, ok)
	}
}

func TestEqualWeights(t *testing.T) {
	runEdges(t, 4, 2, [][3]int{
		{1, 2, 5},
		{1, 3, 5},
		{1, 4, 5},
		{2, 3, 5},
		{3, 4, 5},
	}, 15)
}

func TestLargeGap(t *testing.T) {
	edges := [][3]int{
		{1, 2, 100000},
		{1, 3, 100000},
		{1, 4, 1},
		{2, 3, 1},
		{3, 4, 1},
		{2, 4, 100000},
	}
	checkAgainstBrute(t, 0, 4, 1, edges)
	checkAgainstBrute(t, 1, 4, 2, edges)
}

func TestHeavyCapital(t *testing.T) {
	runEdges(t, 4, 2, [][3]int{
		{1, 2, 1},
		{1, 4, 100},
		{2, 3, 1},
		{3, 4, 1},
	}, 102)
}

func TestBruteRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(125, 5))
	for trial := range 300 {
		n := 2 + rng.IntN(5)
		edges := randomEdges(rng, n)
		k := rng.IntN(n)
		checkAgainstBrute(t, trial, n, k, edges)
	}
}

func TestBruteComplete(t *testing.T) {
	rng := rand.New(rand.NewPCG(125, 9))
	for trial := range 40 {
		n := 4
		edges := make([][3]int, 0)
		for u := 1; u <= n; u++ {
			for v := u + 1; v <= n; v++ {
				edges = append(edges, [3]int{u, v, 1 + rng.IntN(15)})
			}
		}
		for k := range n {
			checkAgainstBrute(t, trial*10+k, n, k, edges)
		}
	}
}

func randomEdges(rng *rand.Rand, n int) [][3]int {
	pairs := make([][2]int, 0)
	for u := 1; u <= n; u++ {
		for v := u + 1; v <= n; v++ {
			pairs = append(pairs, [2]int{u, v})
		}
	}
	rng.Shuffle(len(pairs), func(i, j int) {
		pairs[i], pairs[j] = pairs[j], pairs[i]
	})
	limit := n - 1 + rng.IntN(4)
	if limit > len(pairs) {
		limit = len(pairs)
	}
	edges := make([][3]int, limit)
	for i := range edges {
		edges[i] = [3]int{pairs[i][0], pairs[i][1], 1 + rng.IntN(25)}
	}
	return edges
}

func checkAgainstBrute(t *testing.T, trial, n, k int, edges [][3]int) {
	t.Helper()
	got, ok := solve(n, k, edges)
	best, exists := brute(n, k, edges)
	if ok != exists {
		t.Fatalf("trial %d n=%d k=%d edges=%v solve ok=%v brute exists=%v ids=%v", trial, n, k, edges, ok, exists, got)
	}
	if !exists {
		return
	}
	weight, caps, tree := inspect(n, edges, got)
	if !tree || caps != k || weight != best {
		t.Fatalf("trial %d n=%d k=%d edges=%v ids=%v weight=%d caps=%d tree=%v best=%d", trial, n, k, edges, got, weight, caps, tree, best)
	}
}

func runEdges(t *testing.T, n, k int, edges [][3]int, expectWeight int) {
	t.Helper()
	ids, ok := solve(n, k, edges)
	if !ok {
		t.Fatalf("expected weight %d, got no solution", expectWeight)
	}
	weight, caps, tree := inspect(n, edges, ids)
	if !tree || caps != k || weight != expectWeight {
		t.Fatalf("ids %v weight %d caps %d tree %v, want weight %d caps %d", ids, weight, caps, tree, expectWeight, k)
	}
}

func readCase(s string) (int, int, [][3]int) {
	reader := bufio.NewReader(strings.NewReader(s))
	var n, m, k int
	fmt.Fscan(reader, &n, &m, &k)
	edges := make([][3]int, m)
	for i := range edges {
		fmt.Fscan(reader, &edges[i][0], &edges[i][1], &edges[i][2])
	}
	return n, k, edges
}

func inspect(n int, edges [][3]int, ids []int) (int, int, bool) {
	if n == 1 {
		return 0, 0, len(ids) == 0
	}
	if len(ids) != n-1 {
		return 0, 0, false
	}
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
	seen := make(map[int]bool, len(ids))
	weight, caps, parts := 0, 0, n
	for _, id := range ids {
		if id < 1 || id > len(edges) || seen[id] {
			return 0, 0, false
		}
		seen[id] = true
		e := edges[id-1]
		a, b := find(e[0]), find(e[1])
		if a == b {
			return 0, 0, false
		}
		parent[a] = b
		parts--
		weight += e[2]
		if e[0] == 1 || e[1] == 1 {
			caps++
		}
	}
	return weight, caps, parts == 1
}

func brute(n, k int, edges [][3]int) (int, bool) {
	if n == 1 {
		return 0, k == 0
	}
	need := n - 1
	best := 0
	found := false
	picked := make([]int, 0, need)
	var walk func(int)
	walk = func(start int) {
		if len(picked) == need {
			weight, caps, tree := inspect(n, edges, picked)
			if tree && caps == k && (!found || weight < best) {
				best = weight
				found = true
			}
			return
		}
		if len(edges)-start < need-len(picked) {
			return
		}
		for i := start; i < len(edges); i++ {
			picked = append(picked, i+1)
			walk(i + 1)
			picked = picked[:len(picked)-1]
		}
	}
	walk(0)
	return best, found
}
