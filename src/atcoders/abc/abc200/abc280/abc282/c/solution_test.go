package main

import (
	"bufio"
	"strings"
	"testing"
)

func runSample(t *testing.T, s string, expect string) {
	t.Helper()
	res := drive(bufio.NewReader(strings.NewReader(s)))
	if res != expect {
		t.Fatalf("Sample expect %s, but got %s", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, `8
"a,b"c,d
`, `"a,b"c.d`)
}

func TestSample2(t *testing.T) {
	runSample(t, `5
,,,,,
`, ".....")
}

func TestSample3(t *testing.T) {
	runSample(t, `20
a,"t,"c,"o,"d,"e,"r,
`, `a."t,"c."o,"d."e,"r.`)
}
