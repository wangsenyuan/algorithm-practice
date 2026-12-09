package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"testing"
)

func runSample(t *testing.T, secret string) {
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
		fmt.Fprintln(out, len(secret))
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
			var l, r int
			if _, err := fmt.Sscanf(line, "? %d %d", &l, &r); err != nil {
				done <- verdict{err: fmt.Errorf("bad query %q", line)}
				return
			}
			queries++
			if queries > 5 || l < 1 || r > len(secret) || l > r {
				done <- verdict{err: fmt.Errorf("invalid query %d %d after %d queries", l, r, queries)}
				return
			}
			fmt.Fprintln(out, strings.Count(secret[l-1:r], "1"))
			out.Flush()
		}
	}()

	drive(bufio.NewReader(judgeToProgR), bufio.NewWriter(progToJudgeW))
	progToJudgeW.Close()

	got := <-done
	if got.err != nil {
		t.Fatal(got.err)
	}
	expect := "! NO"
	if strings.Contains(secret, "01") {
		expect = "! YES"
	}
	if got.line != expect {
		t.Fatalf("Sample expect %s, but got %s", expect, got.line)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, "10101")
}

func TestSample2(t *testing.T) {
	runSample(t, "10000")
}

func TestSample3(t *testing.T) {
	runSample(t, "00000")
}

func TestSample4(t *testing.T) {
	runSample(t, "01")
}

func TestSample5(t *testing.T) {
	runSample(t, "10")
}

func TestSample6(t *testing.T) {
	runSample(t, "111000")
}

func TestSample7(t *testing.T) {
	runSample(t, "000111")
}

func TestSample8(t *testing.T) {
	runSample(t, "1111")
}
