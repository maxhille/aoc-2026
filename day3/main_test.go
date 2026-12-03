package main

import (
	"strings"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		grid    string
		squares int
	}{
		{grid: `
			#.###
			.##.#
			##.##
			.#.#.
			.##.#
		`,
			squares: 1,
		},
	}

	for _, tt := range tests {
		r := strings.NewReader(tt.grid)

		got, err := part1(r)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		want := tt.squares
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		grid    string
		squares int
	}{
		{grid: `
			.#...
			....#
			.....
			#....
			...#.
			`,
			squares: 1,
		},
		{grid: `
			#...#
			.....
			.....
			.....
			#...#
			`,
			squares: 1,
		},
		{grid: `
			#..#..#
			.......
			.......
			#..#..#
			.......
			.......
			#..#..#
			`,
			squares: 6,
		},
		{grid: `
			#.###
			.##.#
			##.##
			.#.#.
			.##.#
			`,
			squares: 5,
		},
	}

	for _, tt := range tests {
		r := strings.NewReader(tt.grid)

		got, err := part2(r)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		want := tt.squares
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
}
