package main

import (
	"fmt"
)

func findNextPos(pos int, grid []byte, target byte) (int, int) {
	dst := 0

	for {
		pos = (pos + 1) % len(grid)
		dst++
		if grid[pos] == target {
			break
		}
	}

	return pos, dst
}

func solvePuzzle01(input string, isTest bool) {
	grid := []byte{'r', 'o', 'y', 'g', 'b', 'v'}
	pos := 0
	dst := 0
	res := 0

	for i := range input {
		pos, dst = findNextPos(pos, grid, input[i])
		res += dst
	}

	if isTest {
		fmt.Printf("Test Day 01 Puzzle 01: %d\n", res)
	} else {
		fmt.Printf("Result Day 01 Puzzle 01: %d\n", res)
	}
}

func solvePuzzle02(input string, isTest bool) {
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
