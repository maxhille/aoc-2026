package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func part1(buttons []string) (int, error) {

	distincts, err := loop(false, buttons)
	if err != nil {
		return -1, err
	}

	sum := 0
	for distinct := range distincts {
		x, err := strconv.Atoi(distinct)
		if err != nil {
			return -1, fmt.Errorf("could not parse int: %w", err)
		}
		sum += x
	}

	return sum, nil
}

func part2(buttons []string) (int, error) {
	distincts, err := loop(true, buttons)
	if err != nil {
		return -1, err
	}

	sum := 0
	for distinct := range distincts {
		x, err := strconv.Atoi(distinct)
		if err != nil {
			return -1, fmt.Errorf("could not parse int: %w", err)
		}
		sum += x
	}

	return sum, nil
}

func loop(part2 bool, buttons []string) (map[string]struct{}, error) {
	old := map[string]struct{}{}
	current := map[string]struct{}{"0": {}}

	for press := 0; press <= 3 || part2; press++ {
		new := map[string]struct{}{}
		for number := range current {

			for _, button := range buttons {
				applied, err := apply(number, button)
				if err != nil {
					return nil, err
				}
				if part2 && len(applied) > 4 {
					continue
				}
				if _, ok := old[applied]; ok {
					continue
				}
				new[applied] = struct{}{}
			}

			old[number] = struct{}{}
		}

		if len(new) == 0 {
			break
		}

		current = new
	}

	return old, nil
}

func apply(number, button string) (result string, err error) {
	raw := button[1 : len(button)-1]
	switch {

	// [X->Y]
	case strings.Contains(raw, "->"):
		x := string(raw[0])
		y := string(raw[3])
		return strings.ReplaceAll(number, x, y), nil

	// [*X]
	case strings.HasPrefix(raw, "*"):
		a, err := strconv.Atoi(number)
		if err != nil {
			return result, err
		}
		x, err := strconv.Atoi(raw[1:])
		if err != nil {
			return result, err
		}
		return strconv.Itoa(a * x), nil

	// [/X]
	case strings.HasPrefix(raw, "/"):
		a, err := strconv.Atoi(number)
		if err != nil {
			return result, err
		}
		x, err := strconv.Atoi(raw[1:])
		if err != nil {
			return result, err
		}
		return strconv.Itoa(a / x), nil

	// [oct]
	case raw == "oct":
		x, err := strconv.Atoi(number)
		if err == nil {
			result = strconv.FormatInt(int64(x), 8)
		}
		return result, err

	// [bksp]
	case raw == "bksp":
		if len(number) == 1 {
			result = "0"
			return
		}

		result = number[:len(number)-1]
		return

	// [X]
	default:
		if number == "0" {
			result = raw
		} else {
			result = number + raw
		}
		return

	}
}

func parse(r io.Reader) ([]string, error) {
	bs, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	buttons := strings.Fields(string(bs))

	return buttons, nil
}

func main() {
	{
		file, err := os.Open("day5/input.txt")
		if err != nil {
			panic(err)
		}
		defer file.Close()

		fmt.Println("Part 1")

		buttons, err := parse(file)
		if err != nil {
			fmt.Println(err)
		} else {
			result, err := part1(buttons)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Result", result)
			}
		}
	}
	{
		file, err := os.Open("day5/input.txt")
		if err != nil {
			panic(err)
		}
		defer file.Close()

		fmt.Println("Part 2")

		buttons, err := parse(file)
		if err != nil {
			fmt.Println(err)
		} else {
			result, err := part2(buttons)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Result", result)
			}
		}
	}
}
