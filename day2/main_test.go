package main

import (
	"strings"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		program  string
		distance int
	}{
		{program: "roygbv", distance: 11},
		{program: "vbgyor", distance: 30},
		{program: "vvvvvv", distance: 35},
	}

	for _, tt := range tests {
		r := strings.NewReader(tt.program)

		got, err := part1(r)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		want := tt.distance
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		program  string
		distance int
	}{
		{program: "vrvbvg", distance: 33},
		{program: "groovyyoyo", distance: 55},
		{program: "roygbvroygbvroygbv", distance: 103},
	}

	for _, tt := range tests {
		r := strings.NewReader(tt.program)

		got, err := part2(r)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		want := tt.distance
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
}
