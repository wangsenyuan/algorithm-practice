package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"testing"
)

func runSample(t *testing.T, anchors [][2]int, start [2]int) {
	t.Helper()
	judgeToProgR, judgeToProgW := io.Pipe()
	progToJudgeR, progToJudgeW := io.Pipe()

	type verdict struct {
		line string
		err  error
	}
	done := make(chan verdict, 1)

	go func() {
		defer judgeToProgW.Close()
		in := bufio.NewReader(progToJudgeR)
		out := bufio.NewWriter(judgeToProgW)
		fmt.Fprintln(out, len(anchors))
		for _, p := range anchors {
			fmt.Fprintln(out, p[0], p[1])
		}
		out.Flush()

		x, y := start[0], start[1]
		moves := 0
		for {
			line, err := in.ReadString('\n')
			if err != nil {
				done <- verdict{err: err}
				return
			}
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "!") {
				done <- verdict{line: line}
				return
			}
			var dir string
			var k int
			if _, err := fmt.Sscanf(line, "? %s %d", &dir, &k); err != nil || k < 0 || k > 1_000_000_000 {
				fmt.Fprintln(out, -1)
				out.Flush()
				done <- verdict{err: fmt.Errorf("bad query %q", line)}
				return
			}
			switch dir {
			case "U":
				y += k
			case "D":
				y -= k
			case "L":
				x -= k
			case "R":
				x += k
			default:
				fmt.Fprintln(out, -1)
				out.Flush()
				done <- verdict{err: fmt.Errorf("bad query %q", line)}
				return
			}
			moves++
			if moves > 10 {
				fmt.Fprintln(out, -1)
				out.Flush()
				done <- verdict{err: fmt.Errorf("more than 10 moves")}
				return
			}
			best := abs(anchors[0][0]-x) + abs(anchors[0][1]-y)
			for _, p := range anchors[1:] {
				best = min(best, abs(p[0]-x)+abs(p[1]-y))
			}
			fmt.Fprintln(out, best)
			out.Flush()
		}
	}()

	drive(judgeToProgR, progToJudgeW)
	progToJudgeW.Close()

	got := <-done
	if got.err != nil {
		t.Fatal(got.err)
	}
	var x, y int
	if _, err := fmt.Sscanf(got.line, "! %d %d", &x, &y); err != nil {
		t.Fatalf("bad answer %q", got.line)
	}
	if x != start[0] || y != start[1] {
		t.Fatalf("Sample expect %v, but got %d %d", start, x, y)
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func TestSample1(t *testing.T) {
	runSample(t, [][2]int{{0, 0}}, [2]int{100, 99})
}

func TestSample2(t *testing.T) {
	runSample(t, [][2]int{{1, 1}, {2, 2}, {3, 3}, {-1, -1}}, [2]int{-1, 0})
}

func TestAnchorAtFarCorner(t *testing.T) {
	runSample(t, [][2]int{{1_000_000_000, 1_000_000_000}}, [2]int{-1, 0})
}

func TestOppositeCorners(t *testing.T) {
	runSample(t, [][2]int{{1_000_000_000, 1_000_000_000}}, [2]int{-1_000_000_000, -1_000_000_000})
}

func TestNorthwestAnchor(t *testing.T) {
	runSample(t, [][2]int{{-1_000_000_000, 1_000_000_000}}, [2]int{1_000_000_000, -1_000_000_000})
}
