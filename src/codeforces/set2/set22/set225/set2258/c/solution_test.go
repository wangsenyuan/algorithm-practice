package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"testing"
)

func runSample(t *testing.T, n int, edges [][2]int) {
	t.Helper()
	dist := distances(n, edges)
	diameter := 0
	for u := 1; u <= n; u++ {
		for v := 1; v <= n; v++ {
			diameter = max(diameter, dist[u][v])
		}
	}

	judgeToProgR, judgeToProgW := io.Pipe()
	progToJudgeR, progToJudgeW := io.Pipe()

	type verdict struct {
		line    string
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
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "!") {
				done <- verdict{line: line, queries: queries}
				return
			}
			var u, v, d int
			if _, err := fmt.Sscanf(line, "? %d %d %d", &u, &v, &d); err != nil {
				done <- verdict{err: fmt.Errorf("bad query %q", line)}
				return
			}
			queries++
			if queries > 3*n || u < 1 || u > n || v < 1 || v > n || d < 0 || d > n {
				done <- verdict{err: fmt.Errorf("invalid query %d %d %d after %d queries", u, v, d, queries)}
				return
			}
			ans := 0
			if dist[u][v] >= d {
				ans = 1
			}
			fmt.Fprintln(out, ans)
			out.Flush()
		}
	}()

	drive(bufio.NewReader(judgeToProgR), bufio.NewWriter(progToJudgeW))
	progToJudgeW.Close()

	got := <-done
	if got.err != nil {
		t.Fatal(got.err)
	}
	var u, v, d int
	if _, err := fmt.Sscanf(got.line, "! %d %d %d", &u, &v, &d); err != nil {
		t.Fatalf("bad answer %q", got.line)
	}
	if u < 1 || u > n || v < 1 || v > n || dist[u][v] != d || d != diameter {
		t.Fatalf("Sample expect a diameter of length %d, but got %s", diameter, got.line)
	}
}

func distances(n int, edges [][2]int) [][]int {
	adj := make([][]int, n+1)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], e[1])
		adj[e[1]] = append(adj[e[1]], e[0])
	}
	dist := make([][]int, n+1)
	for s := 1; s <= n; s++ {
		dist[s] = make([]int, n+1)
		for i := range dist[s] {
			dist[s][i] = -1
		}
		queue := []int{s}
		dist[s][s] = 0
		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
			for _, v := range adj[u] {
				if dist[s][v] >= 0 {
					continue
				}
				dist[s][v] = dist[s][u] + 1
				queue = append(queue, v)
			}
		}
	}
	return dist
}

func TestSample1(t *testing.T) {
	runSample(t, 4, [][2]int{{1, 2}, {2, 3}, {3, 4}})
}

func TestSample2(t *testing.T) {
	runSample(t, 2, [][2]int{{1, 2}})
}

func TestSample3(t *testing.T) {
	runSample(t, 4, [][2]int{{1, 2}, {1, 3}, {1, 4}})
}
