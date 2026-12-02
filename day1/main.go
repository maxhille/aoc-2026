package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

type container struct {
	id    int
	count int
}

func main() {
	{
		file, err := os.Open("day1/input.txt")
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
		file, err := os.Open("day1/input.txt")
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

func part1(r io.Reader) (int, error) {
	containers, err := parse(r)
	if err != nil {
		return -1, err
	}

	sort.Slice(containers, func(i, j int) bool {
		return containers[i].count > containers[j].count
	})

	return containers[0].id * containers[1].id * containers[2].id, nil
}

func part2(r io.Reader) (int, error) {
	containers, err := parse(r)
	if err != nil {
		return -1, err
	}

	sort.Slice(containers, func(i, j int) bool {
		return containers[i].count < containers[j].count
	})

	return containers[0].id * containers[1].id * containers[2].id, nil
}

func parse(r io.Reader) ([]container, error) {
	input := bufio.NewScanner(r)
	parsed := map[int]int{}
	for input.Scan() {
		line := input.Text()

		parts := strings.Fields(line)
		if len(parts) < 1 {
			continue
		}

		int, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("invalid integer %q: %v\n", parts[1], err)
		}

		_, ok := parsed[int]
		if ok {
			parsed[int]++
		} else {
			parsed[int] = 0
		}

	}

	if input.Err() != nil {
		return nil, input.Err()
	}

	var containers []container
	for id, count := range parsed {
		containers = append(containers, container{id: id, count: count})
	}

	return containers, nil
}
