package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
)

func runSample(t *testing.T, edges [][3]int) {
	t.Helper()
	n := len(edges) + 1
	dist := distances(n, edges)
	diameter := 0
	for u := 1; u <= n; u++ {
		for v := 1; v <= n; v++ {
			diameter = max(diameter, dist[u][v])
		}
	}

	got, queries := interact(t, n, dist)
	if got != diameter {
		t.Fatalf("Sample expect diameter %d, but got %d", diameter, got)
	}
	if queries > 9 {
		t.Fatalf("too many queries: %d", queries)
	}

	queries = 0
	ask := func(a []int, b []int) int {
		queries++
		return maxCross(t, dist, a, b, queries)
	}
	if solve1(n, ask) != diameter {
		t.Fatalf("bit partition expect diameter %d", diameter)
	}
	if queries > 9 {
		t.Fatalf("bit partition used %d queries", queries)
	}
}

func interact(t *testing.T, n int, dist [][]int) (int, int) {
	t.Helper()
	judgeToProgR, judgeToProgW := io.Pipe()
	progToJudgeR, progToJudgeW := io.Pipe()

	type verdict struct {
		ans     int
		queries int
		err     error
	}
	done := make(chan verdict, 1)
	go func() {
		defer judgeToProgW.Close()
		in := bufio.NewReader(progToJudgeR)
		out := bufio.NewWriter(judgeToProgW)
		fmt.Fprintln(out, n)
		out.Flush()

		queries := 0
		for {
			line, err := in.ReadString('\n')
			if err != nil {
				done <- verdict{err: err}
				return
			}
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[0] == "-1" {
				ans, err := strconv.Atoi(fields[1])
				if err != nil {
					done <- verdict{err: err}
					return
				}
				done <- verdict{ans: ans, queries: queries}
				return
			}
			queries++
			value, err := answerQuery(dist, fields, queries)
			if err != nil {
				done <- verdict{err: err}
				return
			}
			fmt.Fprintln(out, value)
			out.Flush()
		}
	}()

	drive(bufio.NewReader(judgeToProgR), bufio.NewWriter(progToJudgeW))
	progToJudgeW.Close()

	got := <-done
	if got.err != nil {
		t.Fatal(got.err)
	}
	return got.ans, got.queries
}

func answerQuery(dist [][]int, fields []string, queries int) (int, error) {
	n := len(dist) - 1
	if queries > 9 || len(fields) < 2 {
		return 0, fmt.Errorf("invalid query %q", strings.Join(fields, " "))
	}
	k1, err1 := strconv.Atoi(fields[0])
	k2, err2 := strconv.Atoi(fields[1])
	if err1 != nil || err2 != nil || k1 < 1 || k2 < 1 || k1+k2 > n || len(fields) != 2+k1+k2 {
		return 0, fmt.Errorf("invalid query %q", strings.Join(fields, " "))
	}
	a := make([]int, k1)
	b := make([]int, k2)
	seen := make([]bool, n+1)
	for i := range k1 {
		x, err := strconv.Atoi(fields[2+i])
		if err != nil || x < 1 || x > n || seen[x] {
			return 0, fmt.Errorf("invalid node in %q", strings.Join(fields, " "))
		}
		seen[x] = true
		a[i] = x
	}
	for i := range k2 {
		x, err := strconv.Atoi(fields[2+k1+i])
		if err != nil || x < 1 || x > n || seen[x] {
			return 0, fmt.Errorf("invalid node in %q", strings.Join(fields, " "))
		}
		seen[x] = true
		b[i] = x
	}
	return maxCross(nil, dist, a, b, queries), nil
}

func maxCross(t *testing.T, dist [][]int, a []int, b []int, queries int) int {
	if t != nil && (len(a) == 0 || len(b) == 0) {
		t.Fatalf("empty set after %d queries", queries)
	}
	best := 0
	for _, u := range a {
		for _, v := range b {
			best = max(best, dist[u][v])
		}
	}
	return best
}

func distances(n int, edges [][3]int) [][]int {
	adj := make([][][2]int, n+1)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], [2]int{e[1], e[2]})
		adj[e[1]] = append(adj[e[1]], [2]int{e[0], e[2]})
	}
	dist := make([][]int, n+1)
	for s := 1; s <= n; s++ {
		dist[s] = make([]int, n+1)
		for i := range dist[s] {
			dist[s][i] = -1
		}
		dist[s][s] = 0
		stack := []int{s}
		for len(stack) > 0 {
			u := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, e := range adj[u] {
				v, w := e[0], e[1]
				if dist[s][v] >= 0 {
					continue
				}
				dist[s][v] = dist[s][u] + w
				stack = append(stack, v)
			}
		}
	}
	return dist
}

func TestSample1(t *testing.T) {
	// dist(1, 5) = 9, diameter = dist(3, 5) = 10.
	runSample(t, [][3]int{{3, 1, 1}, {1, 2, 3}, {2, 4, 5}, {4, 5, 1}})
}

func TestSample2(t *testing.T) {
	runSample(t, [][3]int{{1, 2, 99}})
}

func TestSample3(t *testing.T) {
	runSample(t, [][3]int{{1, 2, 1}, {1, 3, 5}, {1, 4, 3}})
}

func TestSample4(t *testing.T) {
	runSample(t, [][3]int{{1, 2, 1}, {2, 3, 1}, {3, 4, 5}, {2, 5, 10}})
}

func TestSample5(t *testing.T) {
	edges := make([][3]int, 99)
	for i := range edges {
		edges[i] = [3]int{i + 1, i + 2, 1}
	}
	runSample(t, edges)
}
