package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const waypoints = "roygbv"

func part1(r io.Reader) (int, error) {
	p, err := parse(r)
	if err != nil {
		return -1, err
	}

	distance := 0
	for _, b := range p {
		i := strings.IndexRune(waypoints, b)
		if i == -1 {
			return -1, fmt.Errorf("invalid instruction %s", string(b))
		}

		diff := i - distance%len(waypoints)

		if diff > 0 {
			distance += diff
		} else {
			distance += len(waypoints) + diff
		}
	}

	return distance, nil
}

func part2(r io.Reader) (int, error) {
	program, err := parse(r)
	if err != nil {
		return -1, err
	}

	distance := 0
	best := len(waypoints)
	// until the program is empty
	for len(program) > 0 {
		// can we get best?
		i := strings.IndexByte(program, waypoints[(distance+best)%len(waypoints)])

		// not available. take next best
		if i == -1 {
			best -= 1
			continue
		}

		// use it
		distance += best
		program = program[:i] + program[i+1:]
		best = len(waypoints)
	}

	return distance, nil
}

func parse(r io.Reader) (string, error) {
	bs, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}

	// trim EOF
	return strings.TrimSpace(string(bs)), nil
}

func main() {
	{
		file, err := os.Open("day2/input.txt")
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
		file, err := os.Open("day2/input.txt")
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
