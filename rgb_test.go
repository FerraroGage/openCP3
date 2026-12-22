package main

import "testing"

func TestParseRGB(t *testing.T) {
	if g, ok := parseRGB([]byte{'C', 'S', '2', 2, 1, 1, 2, 3, 4, 5, 6}); !ok || g.at(239, 0).R != 4 || g.at(0, 319).B != 3 {
		t.Fatal("bad grid", g, ok)
	}
	for _, b := range [][]byte{nil, []byte("CS2"), {'C', 'S', '2', 9, 9, 1}, {'C', 'S', '2', 0, 0, 1, 2, 3}, []byte("junk junk")} {
		if _, ok := parseRGB(b); ok {
			t.Fatal("took a bad packet", b)
		}
	}
}

func TestCut(t *testing.T) {
	for _, s := range []string{"", "ring", "triangle", "hexagon", "diamond", "line", "corners"} {
		for _, p := range outline(s, 5, 5, 200, 300, 20) {
			l := length(p)
			if got := length(cut(p, l*0.25, l*0.5)); got < l*0.249 || got > l*0.251 {
				t.Errorf("%s: %v of %v", s, got, l)
			}
		}
	}
}
