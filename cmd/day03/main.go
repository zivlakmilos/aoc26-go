package main

import (
	"fmt"
	"strings"
)

type Pos struct {
	x int
	y int
}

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

	grid := parseInput(input)
	trees := []Pos{}

	for row := range grid {
		for col := range grid {
			if grid[row][col] == '#' {
				trees = append(trees, Pos{
					x: col,
					y: row,
				})
			}
		}
	}

	for i := range trees {
		pos1 := trees[i]
		for j := range trees {
			if i == j {
				continue
			}
			pos2 := trees[j]

			dx := pos2.x - pos1.x
			dy := pos2.y - pos1.y

			pos3 := Pos{
				x: pos2.x + dy,
				y: pos2.y - dx,
			}
			pos4 := Pos{
				x: pos1.x + dy,
				y: pos1.y - dx,
			}

			if pos3.y < 0 || pos3.y >= len(grid) {
				continue
			}
			if pos4.y < 0 || pos4.y >= len(grid) {
				continue
			}
			if pos3.x < 0 || pos3.x >= len(grid[pos3.y]) {
				continue
			}
			if pos4.x < 0 || pos4.x >= len(grid[pos4.y]) {
				continue
			}
			if grid[pos3.y][pos3.x] != '#' || grid[pos4.y][pos4.x] != '#' {
				continue
			}

			res++
		}
	}

	res /= 4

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
