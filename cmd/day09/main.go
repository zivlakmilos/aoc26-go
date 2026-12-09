package main

import (
	"fmt"
	"slices"
	"strings"
)

type direction struct {
	dx, dy int
}

func (d direction) opposite() direction {
	return direction{-d.dx, -d.dy}
}

var (
	up    = direction{0, -1}
	down  = direction{0, 1}
	left  = direction{-1, 0}
	right = direction{1, 0}

	directions  = []direction{up, down, left, right}
	connections = map[byte][]direction{
		'|': {up, down},
		'-': {left, right},
		'F': {right, down},
		'7': {left, down},
		'L': {right, up},
		'J': {left, up},
	}
)

func connects(pipe byte, d direction) bool {
	return slices.Contains(connections[pipe], d)
}

var (
	possibleValues = []byte{'|', '-', 'F', '7', 'L', 'J'}
	valuesTime     = map[byte]int{
		'#': 0,
		'.': 0,
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}
)

func parseInput(input string) [][]byte {
	res := [][]byte{}

	for line := range strings.SplitSeq(input, "\n") {
		res = append(res, []byte(line))
	}

	return res
}

func getValue(input [][]byte, x int, y int) byte {
	if y < 0 || y >= len(input) {
		return '#'
	}
	if x < 0 || x >= len(input[y]) {
		return '#'
	}

	return input[y][x]
}

func isValid(input [][]byte, x int, y int, value byte) bool {
	if _, ok := connections[value]; !ok {
		panic("error value not valid")
	}

	for _, d := range directions {
		v := getValue(input, x+d.dx, y+d.dy)
		if v == '.' {
			continue
		}
		if connects(value, d) {
			if !connects(v, d.opposite()) {
				return false
			}
		} else if connects(v, d.opposite()) {
			return false
		}
	}

	return true
}

func findPossibleValues(input [][]byte, x int, y int) []byte {
	res := []byte{}

	if v := getValue(input, x, y); v != '.' {
		return []byte{v}
	}

	for _, val := range possibleValues {
		if isValid(input, x, y, val) {
			res = append(res, val)
		}
	}

	return res
}

func deduceTraces(grid [][]byte) bool {
	res := false

	for y := range grid {
		for x := range grid[y] {
			possibleValues := findPossibleValues(grid, x, y)
			if len(possibleValues) == 1 && possibleValues[0] != getValue(grid, x, y) {
				grid[y][x] = possibleValues[0]
				res = true
			}
		}
	}

	return res
}

func calculateTime(grid [][]byte) int {
	res := 0

	for y := range grid {
		for x := range grid[y] {
			ch := getValue(grid, x, y)
			res += valuesTime[ch] * (1 + y + 1000*x)
		}
	}

	return res
}

func solvePuzzle01(input string, isTest bool) {
	res := 0

	grid := parseInput(input)

	isRunning := true
	for isRunning {
		isRunning = deduceTraces(grid)
	}

	res = calculateTime(grid)

	if isTest {
		fmt.Printf("Test Day 09 Puzzle 01: %d\n", res)
	} else {
		fmt.Printf("Result Day 09 Puzzle 01: %d\n", res)
	}
}

func solvePuzzle02(input string, isTest bool) {
	res := 0

	if isTest {
		fmt.Printf("Test Day 09 Puzzle 02: %d\n", res)
	} else {
		fmt.Printf("Result Day 09 Puzzle 02: %d\n", res)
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
