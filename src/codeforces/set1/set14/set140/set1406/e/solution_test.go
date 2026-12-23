package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"testing"
)

func runCase(t *testing.T, n, x int) int {
	t.Helper()
	judgeToProgR, judgeToProgW := io.Pipe()
	progToJudgeR, progToJudgeW := io.Pipe()

	type verdict struct {
		queries int
		err     error
	}
	done := make(chan verdict, 1)

	go func() {
		defer judgeToProgW.Close()
		in := bufio.NewReader(progToJudgeR)
		out := bufio.NewWriter(judgeToProgW)
		alive := make([]bool, n+1)
		for i := 1; i <= n; i++ {
			alive[i] = true
		}
		count := func(a int) int {
			c := 0
			for v := a; v <= n; v += a {
				if alive[v] {
					c++
				}
			}
			return c
		}
		queries := 0
		for {
			line, err := in.ReadString('\n')
			if err != nil {
				done <- verdict{err: err}
				return
			}
			var op string
			var a int
			if _, err := fmt.Sscanf(strings.TrimSpace(line), "%s %d", &op, &a); err != nil {
				done <- verdict{err: fmt.Errorf("bad query %q", line)}
				return
			}
			queries++
			if queries > 10000 {
				done <- verdict{err: fmt.Errorf("more than 10000 queries")}
				return
			}
			switch op {
			case "A":
				if a < 1 || a > n {
					done <- verdict{err: fmt.Errorf("bad A %d", a)}
					return
				}
				fmt.Fprintln(out, count(a))
				out.Flush()
			case "B":
				if a < 2 || a > n {
					done <- verdict{err: fmt.Errorf("bad B %d", a)}
					return
				}
				fmt.Fprintln(out, count(a))
				out.Flush()
				for v := a; v <= n; v += a {
					if v != x {
						alive[v] = false
					}
				}
			case "C":
				if a != x {
					done <- verdict{queries: queries, err: fmt.Errorf("n=%d expect %d, got %d", n, x, a)}
					return
				}
				done <- verdict{queries: queries}
				return
			default:
				done <- verdict{err: fmt.Errorf("bad query %q", line)}
				return
			}
		}
	}()

	drive(n, judgeToProgR, progToJudgeW)
	progToJudgeW.Close()
	got := <-done
	if got.err != nil {
		t.Fatal(got.err)
	}
	return got.queries
}

func TestSampleLike(t *testing.T) {
	for x := 1; x <= 10; x++ {
		runCase(t, 10, x)
	}
}

func TestAllSmall(t *testing.T) {
	for n := 1; n <= 80; n++ {
		for x := 1; x <= n; x++ {
			runCase(t, n, x)
		}
	}
}

func TestLargeWorst(t *testing.T) {
	n := 100000
	xs := []int{1, 2, 4, 36, 720, 65536, 99707, 99991, 99999, 100000}
	for _, x := range xs {
		q := runCase(t, n, x)
		if q > 10000 {
			t.Fatalf("n=%d x=%d used %d queries", n, x, q)
		}
	}
}
