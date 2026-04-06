package main

import (
	"reflect"
	"testing"
)

func TestExpandCombinedShortOptsTk2(t *testing.T) {
	in := []string{"-tk", "2", "-r", "10000"}
	want := []string{"-t", "-k", "2", "-r", "10000"}
	got := expandCombinedShortOpts(in)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}

func TestExpandCombinedShortOptsTkGlued(t *testing.T) {
	in := []string{"-tk2", "-r", "10000"}
	want := []string{"-t", "-k", "2", "-r", "10000"}
	got := expandCombinedShortOpts(in)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}

func TestExpandCombinedShortOptsNoExpandInvalid(t *testing.T) {
	in := []string{"-t!"}
	got := expandCombinedShortOpts(in)
	if !reflect.DeepEqual(got, in) {
		t.Fatalf("got %#v want %#v (invalid cluster unchanged)", got, in)
	}
}

func TestExpandCombinedShortOptsDoubleDash(t *testing.T) {
	in := []string{"-k", "2", "--", "-tk"}
	want := []string{"-k", "2", "--", "-tk"}
	got := expandCombinedShortOpts(in)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}

func TestExpandCombinedShortOptsTr100(t *testing.T) {
	// getopt: -tr is -t and -r; 100 is the next argv (range operand), not an option arg.
	in := []string{"-tr", "100"}
	want := []string{"-t", "-r", "100"}
	got := expandCombinedShortOpts(in)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}
