package main

import (
	"strconv"
	"testing"
)

func TestIsRandomOpt(t *testing.T) {
	for _, s := range []string{"r", "ra", "ran", "rand", "rando", "random"} {
		if !isRandomOpt(s) {
			t.Fatalf("isRandomOpt(%q) want true", s)
		}
	}
	for _, s := range []string{"", "randx", "randomness", "Random"} {
		if isRandomOpt(s) {
			t.Fatalf("isRandomOpt(%q) want false", s)
		}
	}
}

func TestParseRange(t *testing.T) {
	u32max := ^uint32(0)
	cases := []struct {
		in       string
		min, max uint32
		err      error
	}{
		{"3", 3, 3, nil},
		{"3-5", 3, 5, nil},
		{"3..5", 3, 5, nil},
		{"3-1", 3, 1, nil},
		{"-1..2", u32max - 1, 2, nil},
		{"2..-1", 2, u32max - 1, nil},
		{"-1", u32max - 1, 1, nil},
		{"", 0, 0, strconv.ErrSyntax},
		{"3-5x", 0, 0, strconv.ErrSyntax},
		{"2..", 0, 0, strconv.ErrSyntax},
	}
	for _, tc := range cases {
		min, max, err := parseRange(tc.in)
		if tc.err != nil {
			if err == nil {
				t.Fatalf("%q: want error %v, got (%d,%d) nil", tc.in, tc.err, min, max)
			}
			continue
		}
		if err != nil || min != tc.min || max != tc.max {
			t.Fatalf("%q: got (%d,%d) %v want (%d,%d) nil", tc.in, min, max, err, tc.min, tc.max)
		}
	}
}
