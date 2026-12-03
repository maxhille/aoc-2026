package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

type point struct {
	x, y int
}

type grid struct {
	points map[point]struct{}
	width  int
	height int
}

func (g grid) String() string {
	var sb strings.Builder

	for y := range g.height {
		for x := range g.width {
			if _, ok := g.points[point{x, y}]; ok {
				sb.WriteString("#")
			} else {
				sb.WriteString(".")
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

func part1(r io.Reader) (int, error) {
	g, err := parse(r)
	if err != nil {
		return -1, err
	}

	fmt.Println(g)

	squares := 0
	// every top-left corner is a candidate
	for tl := range g.points {
		// for all bottom-left candidates check for square
		for y := (tl.y + 1); y <= g.height; y++ {
			bl := point{tl.x, y}
			if _, ok := g.points[bl]; !ok {
				continue
			}
			l := y - tl.y

			// check top-right
			tr := point{tl.x + l, tl.y}
			if _, ok := g.points[tr]; !ok {
				continue
			}

			// check bottom-right
			br := point{tl.x + l, bl.y}
			if _, ok := g.points[br]; !ok {
				continue
			}

			squares++
		}
	}

	return squares, nil
}

func part2(r io.Reader) (int, error) {
	g, err := parse(r)
	if err != nil {
		return -1, err
	}

	fmt.Println(g)

	squares := 0
	// every top-left corner is a candidate
	for tl := range g.points {
		// bottom-left corners is everything in (0-x, y-y_max)
		// for all bottom-left candidates check for square
		for x := 0; x <= tl.x; x++ {
			for y := (tl.y + 1); y < g.height; y++ {
				bl := point{x, y}
				if _, ok := g.points[bl]; !ok {
					continue
				}

				// vector
				v := point{x: bl.x - tl.x, y: bl.y - tl.y}

				// check top-right
				tr := point{tl.x + v.y, tl.y - v.x}
				if _, ok := g.points[tr]; !ok {
					continue
				}

				// check bottom-right
				br := point{tr.x + v.x, tr.y + v.y}
				if _, ok := g.points[br]; !ok {
					continue
				}

				squares++
			}
		}
	}

	return squares, nil
}

func parse(r io.Reader) (grid, error) {
	input := bufio.NewScanner(r)
	g := grid{points: make(map[point]struct{})}
	y := 0
	width := 0
	for input.Scan() {
		line := strings.TrimSpace(input.Text())

		// skip EOF
		if len(line) == 0 {
			continue
		}

		width = len(line)

		for x := range line {
			if line[x] == byte('#') {
				g.points[point{x, y}] = struct{}{}
			}
		}

		y++
	}

	g.width = width
	g.height = y

	return g, input.Err()
}

func main() {
	{
		file, err := os.Open("day3/input.txt")
		if err != nil {
			panic(err)
		}
		defer file.Close()

		fmt.Println("Part 1")
		result, err := part1(file)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println(result)
		}
	}
	{
		file, err := os.Open("day3/input.txt")
		if err != nil {
			panic(err)
		}
		defer file.Close()

		fmt.Println("Part 2")
		result, err := part2(file)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println(result)
		}
	}
}
