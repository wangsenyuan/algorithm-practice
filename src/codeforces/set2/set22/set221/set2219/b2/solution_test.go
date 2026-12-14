package main

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
)

func runSample(t *testing.T, secret []int, expect []int) {
	t.Helper()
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
		fmt.Fprintln(out, len(secret)/2)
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
			fields := strings.Fields(line)
			if len(fields) < 2 || fields[0] != "?" {
				done <- verdict{err: fmt.Errorf("bad query %q", line)}
				return
			}
			var k int
			if _, err := fmt.Sscan(fields[1], &k); err != nil || k < 1 || len(fields) != k+2 {
				done <- verdict{err: fmt.Errorf("bad query %q", line)}
				return
			}
			seen := map[int]int{}
			used := map[int]bool{}
			for _, field := range fields[2:] {
				var s int
				if _, err := fmt.Sscan(field, &s); err != nil || s < 1 || s > len(secret) || used[s] {
					done <- verdict{err: fmt.Errorf("bad index in %q", line)}
					return
				}
				used[s] = true
				seen[secret[s-1]]++
			}
			queries++
			if queries > 33 {
				fmt.Fprintln(out, -1)
				out.Flush()
				done <- verdict{err: fmt.Errorf("more than 33 queries")}
				return
			}
			once := 0
			for _, count := range seen {
				if count == 1 {
					once++
				}
			}
			fmt.Fprintln(out, once)
			out.Flush()
		}
	}()

	drive(judgeToProgR, progToJudgeW)
	progToJudgeW.Close()

	got := <-done
	if got.err != nil {
		t.Fatal(got.err)
	}
	var x, y, z int
	if _, err := fmt.Sscanf(got.line, "! %d %d %d", &x, &y, &z); err != nil {
		t.Fatalf("bad answer %q", got.line)
	}
	gotIdx := []int{x, y, z}
	slices.Sort(gotIdx)
	if !slices.Equal(gotIdx, expect) {
		t.Fatalf("Sample expect %v, but got %v", expect, gotIdx)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, []int{1, 1, 1, 2, 2}, []int{1, 2, 3})
}
