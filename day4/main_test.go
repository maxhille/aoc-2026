package main

import (
	"slices"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		barcode      string
		instructions string
	}{
		{barcode: "rgbrgbrgbr", instructions: "rgb"},
		{barcode: "?rv", instructions: "vr"},
		{barcode: "??", instructions: "a"},
	}

	for _, tt := range tests {
		got := part1(tt.barcode)

		want := tt.instructions
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		barcode      string
		instructions string
	}{
		{barcode: "rgbrgbrgbr", instructions: "rgb"},
		{barcode: "?rv", instructions: "vr"},
		{barcode: "??", instructions: "?"},
	}

	for _, tt := range tests {
		got := part2(tt.barcode)

		want := tt.instructions
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
}

func TestDigits(t *testing.T) {
	tests := []struct {
		n      int
		digits []int
	}{
		{n: 0, digits: []int{0}},
		{n: 1, digits: []int{1}},
		{n: 2, digits: []int{2}},
		{n: 3, digits: []int{0, 0}},
		{n: 4, digits: []int{0, 1}},
		{n: 5, digits: []int{0, 2}},
		{n: 6, digits: []int{1, 0}},
		{n: 7, digits: []int{1, 1}},
		{n: 8, digits: []int{1, 2}},
		{n: 9, digits: []int{2, 0}},
		{n: 10, digits: []int{2, 1}},
		{n: 11, digits: []int{2, 2}},
		{n: 12, digits: []int{0, 0, 0}},
	}

	radix := 3

	for _, tt := range tests {
		got := digits(radix, tt.n)

		want := tt.digits
		if !slices.Equal(got, want) {
			t.Errorf("%v: got %+v, want %+v", tt.n, got, want)
		}
	}
}

func TestMatches(t *testing.T) {
	tests := []struct {
		barcode      string
		instructions string
	}{
		{barcode: "rgbrgbrgbr", instructions: "rgb"},
		{barcode: "?rv", instructions: "vr"},
		{barcode: "??", instructions: "a"},
	}

	for _, tt := range tests {
		if !matches(tt.barcode, tt.instructions) {
			t.Errorf("no match: %v", tt)
		}
	}
}
