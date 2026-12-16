package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println(drive(reader))
}

func drive(reader *bufio.Reader) int {
	var n, m int
	fmt.Fscan(reader, &n, &m)
	grid := make([][]int, n)
	for i := range grid {
		grid[i] = make([]int, m)
		for j := range grid[i] {
			fmt.Fscan(reader, &grid[i][j])
		}
	}
	return solve(grid)
}

func solve(grid [][]int) int {
	n, m := len(grid), len(grid[0])
	source, sink := n*m, n*m+1
	graph := make([][]edge, n*m+2)
	addEdge := func(u, v, cost int) {
		graph[u] = append(graph[u], edge{v, len(graph[v]), 1, cost})
		graph[v] = append(graph[v], edge{u, len(graph[u]) - 1, 0, -cost})
	}
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for r := range n {
		for c := range m {
			v := r*m + c
			if (r+c)%2 != 0 {
				addEdge(v, sink, 0)
				continue
			}
			addEdge(source, v, 0)
			for _, dir := range dirs {
				x, y := r+dir[0], c+dir[1]
				if x < 0 || x >= n || y < 0 || y >= m {
					continue
				}
				cost := 0
				if grid[r][c] != grid[x][y] {
					cost = 1
				}
				addEdge(v, x*m+y, cost)
			}
		}
	}

	answer := 0
	for flow := 0; flow < n*m/2; flow++ {
		const inf = int(1e9)
		dist := make([]int, len(graph))
		prevV := make([]int, len(graph))
		prevE := make([]int, len(graph))
		inQueue := make([]bool, len(graph))
		for i := range dist {
			dist[i] = inf
		}
		dist[source] = 0
		queue := []int{source}
		inQueue[source] = true
		for head := 0; head < len(queue); head++ {
			u := queue[head]
			inQueue[u] = false
			for i, e := range graph[u] {
				if e.cap == 0 || dist[e.to] <= dist[u]+e.cost {
					continue
				}
				dist[e.to] = dist[u] + e.cost
				prevV[e.to], prevE[e.to] = u, i
				if !inQueue[e.to] {
					queue = append(queue, e.to)
					inQueue[e.to] = true
				}
			}
		}
		answer += dist[sink]
		for v := sink; v != source; v = prevV[v] {
			u, i := prevV[v], prevE[v]
			reverse := graph[u][i].rev
			graph[u][i].cap--
			graph[v][reverse].cap++
		}
	}
	return answer
}

type edge struct {
	to, rev, cap, cost int
}
