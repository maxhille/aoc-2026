package main

import (
	"strings"
	"testing"
)

const example = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestPart1(t *testing.T) {
	r := strings.NewReader(example)

	got, err := part1(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := 186276
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestPart2(t *testing.T) {
	r := strings.NewReader(example)

	got, err := part2(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := 193050
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
