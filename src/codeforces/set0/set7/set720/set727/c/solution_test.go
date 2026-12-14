package main

import (
	"reflect"
	"testing"
)

func TestSample1(t *testing.T) {
	want := []int{4, 6, 1, 5, 5}
	queries := 0
	ask := func(i, j int) int {
		queries++
		if i < 1 || i > len(want) || j < 1 || j > len(want) || i == j {
			t.Fatalf("invalid query: %d %d", i, j)
		}
		if queries > len(want) {
			t.Fatal("exceeded query limit")
		}
		return want[i-1] + want[j-1]
	}
	got := solve(len(want), ask)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}
