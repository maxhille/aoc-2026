package main

import (
	"strings"
	"testing"
)

func TestPart1(t *testing.T) {
	input := strings.NewReader(`
		[9] [*9] [/2] [1->9] [oct] [bksp]
	`)
	buttons, err := parse(input)
	if err != nil {
		t.Fatalf("cannot parse: %v", err)
	}

	got, err := part1(buttons)
	if err != nil {
		t.Fatalf("cannot run part: %v", err)
	}

	want := 4268
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestPart2(t *testing.T) {
	input := strings.NewReader(`
		[9] [*9] [/2] [1->9] [oct] [bksp]
	`)
	buttons, err := parse(input)
	if err != nil {
		t.Fatalf("cannot parse: %v", err)
	}

	got, err := part2(buttons)
	if err != nil {
		t.Fatalf("cannot run part: %v", err)
	}

	want := 35332647
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
