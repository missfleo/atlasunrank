package main

import "testing"

func TestParseURange(t *testing.T) {
	cases := []struct {
		in       string
		min, max uint32
	}{
		{"10000", 10000, 10000},
		{"1-3", 1, 3},
		{"3-1", 3, 1},
		{"5..10", 5, 10},
	}
	for _, tc := range cases {
		min, max, err := parseURange(tc.in)
		if err != nil || min != tc.min || max != tc.max {
			t.Fatalf("%q: got (%d,%d) %v want (%d,%d)", tc.in, min, max, err, tc.min, tc.max)
		}
	}
}

func TestCountRangeItemsSingleNumberMeans1ToN(t *testing.T) {
	// plain digits => rstart=1, rstop=n => n items
	n, err := countRangeItems([]string{"10"})
	if err != nil {
		t.Fatal(err)
	}
	if n != 10 {
		t.Fatalf("got %d want 10", n)
	}
}
