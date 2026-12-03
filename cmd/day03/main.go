package main

import (
	"fmt"
	"strings"
)

func parseInput(input string) [][]byte {
	res := [][]byte{}

	for line := range strings.SplitSeq(input, "\n") {
		row := make([]byte, len(line))
		for i := range line {
			row[i] = line[i]
		}
		res = append(res, row)
	}

	return res
}

func solvePuzzle01(input string, isTest bool) {
	res := 0

	grid := parseInput(input)
	for row := range grid {
		for col := range grid {
			if grid[row][col] != '#' {
				continue
			}

			for n := 1; (col+n) < len(grid[row]) && (row+n) < len(grid); n++ {
				if grid[row][col+n] == '#' && grid[row+n][col] == '#' && grid[row+n][col+n] == '#' {
					res++
				}
			}
		}
	}

	if isTest {
		fmt.Printf("Test Day 03 Puzzle 01: %d\n", res)
	} else {
		fmt.Printf("Result Day 03 Puzzle 01: %d\n", res)
	}
}

func solvePuzzle02(input string, isTest bool) {
	res := 0

	if isTest {
		fmt.Printf("Test Day 03 Puzzle 02: %d\n", res)
	} else {
		fmt.Printf("Result Day 03 Puzzle 02: %d\n", res)
	}
}

func main() {
	input := getInput()
	testInput := getTestInput()

	solvePuzzle01(testInput, true)
	solvePuzzle01(input, false)
	fmt.Printf("\n")
	solvePuzzle02(testInput, true)
	solvePuzzle02(input, false)
}
