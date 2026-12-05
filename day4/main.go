package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func part1(barcode string) string {

	fmt.Println("Barcode", barcode)

	// build vocabulary
	var vocab string
	for _, c := range barcode {
		if c == '?' {
			continue
		}

		if strings.Contains(vocab, string(c)) {
			continue
		}

		vocab += string(c)
	}

	// if the vobabulary stayed empty (barcode is only '?')
	if len(vocab) == 0 {
		vocab = "a"
	}

	// brute force vocabulary until solution found, first will also be the shortest
	// #digits will map int -> instructions
	// 1 -> "a"
	// 2 -> "b"
	// 3 -> "c"
	// 4 -> "aa"
	// 5 -> "ab"
	// 6 -> "ac"
	for n := 0; ; n++ {
		var builder strings.Builder
		for _, digit := range digits(len(vocab), n) {
			builder.WriteString(string(vocab[digit]))
		}

		instructions := builder.String()

		if matches(barcode, instructions) {
			return instructions
		}
	}
}

// part1 brute forcing fails for part2
// different approach: cut instruction candidates with increasing length until one fits.
func part2(barcode string) string {

	fmt.Println("Barcode", barcode)

candidate:
	for n := 1; n < len(barcode); n++ {
		instructions := barcode[:n]
		fmt.Println("Candidate", instructions)
		for i := range barcode {
			instruction_idx := i % len(instructions)

			if instructions[instruction_idx] == barcode[i] {
				continue
			}

			if barcode[i] == '?' {
				continue
			}

			if instructions[instruction_idx] == '?' {
				instructions = instructions[:instruction_idx] + string(barcode[i]) + instructions[instruction_idx+1:]
				continue
			}

			continue candidate
		}

		return instructions
	}

	// return trivial solution barcode == instructions
	return barcode
}

func digits(radix, n int) []int {
	length := 1
	capacity := radix

	for n >= capacity {
		n -= capacity
		length++
		capacity *= radix
	}

	digits := make([]int, length)
	for i := length - 1; i >= 0; i-- {
		digits[i] = n % radix
		n /= radix
	}

	return digits
}

func matches(barcode, instructions string) bool {
	if len(instructions) < 1 {
		return false
	}

	for i := 0; i < len(barcode); i++ {
		if barcode[i] == '?' {
			continue
		}

		if barcode[i] != instructions[i%len(instructions)] {
			return false
		}
	}

	return true
}

func parse(r io.Reader) (barcodes []string, err error) {
	input := bufio.NewScanner(r)

	for input.Scan() {
		line := strings.TrimSpace(input.Text())

		// skip EOF
		if len(line) == 0 {
			continue
		}

		barcodes = append(barcodes, line)
	}

	return barcodes, input.Err()
}

func main() {
	{
		file, err := os.Open("day4/input.txt")
		if err != nil {
			panic(err)
		}
		defer file.Close()

		fmt.Println("Part 1")

		barcodes, err := parse(file)
		if err != nil {
			fmt.Println(err)
		} else {
			sum := 0
			for _, barcode := range barcodes {
				instructions := part1(barcode)
				fmt.Println("->", instructions)
				sum += len(instructions)
			}
			fmt.Println("Result", sum)
		}
	}
	{
		file, err := os.Open("day4/input.txt")
		if err != nil {
			panic(err)
		}
		defer file.Close()

		fmt.Println("Part 2")

		barcodes, err := parse(file)
		if err != nil {
			fmt.Println(err)
		} else {
			barcode := strings.Join(barcodes, "")
			instructions := part2(barcode)
			fmt.Println("Result", len(instructions))
		}
	}
}
