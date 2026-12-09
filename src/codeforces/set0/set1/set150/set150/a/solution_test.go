package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, input string, winner int, moves ...int64) {
	t.Helper()
	gotWinner, gotMove := drive(bufio.NewReader(strings.NewReader(input)))
	if gotWinner != winner {
		t.Fatalf("expected winner %d, got %d", winner, gotWinner)
	}
	if winner == 1 {
		for _, move := range moves {
			if int64(gotMove) == move {
				return
			}
		}
		t.Fatalf("expected one of moves %v, got %d", moves, gotMove)
	}
}

func TestSample1(t *testing.T) { runSample(t, "6\n", 2) }
func TestSample2(t *testing.T) { runSample(t, "30\n", 1, 6, 10, 15) }
func TestSample3(t *testing.T) { runSample(t, "1\n", 1, 0) }

func TestFourPrimeFactors(t *testing.T) { runSample(t, "16\n", 1, 4) }
func TestFivePrimeFactors(t *testing.T) { runSample(t, "32\n", 1, 4) }
