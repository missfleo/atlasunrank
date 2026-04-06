package main

import (
	"reflect"
	"testing"
)

func TestSplitGetoptSticky(t *testing.T) {
	in := []string{"-d:", "-k3", "-i6", "-c1", "A", "B"}
	want := []string{"-d", ":", "-k", "3", "-i", "6", "-c", "1", "A", "B"}
	if got := splitGetoptSticky(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}
