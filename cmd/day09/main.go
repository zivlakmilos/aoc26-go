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

func cloneGrid(grid [][]byte) [][]byte {
	res := make([][]byte, len(grid))
	for y := range grid {
		res[y] = append([]byte(nil), grid[y]...)
	}

	return res
}

func countTraces(grid [][]byte) int {
	res := 0

	for y := range grid {
		for x := range grid[y] {
			if grid[y][x] != '#' {
				res++
			}
		}
	}

	return res
}

func loopLength(grid [][]byte, x int, y int, visited [][]bool) int {
	startX, startY := x, y
	prevX, prevY := -1, -1
	length := 0

	for {
		visited[y][x] = true

		nextX, nextY := -1, -1
		for _, d := range connections[grid[y][x]] {
			nx, ny := x+d.dx, y+d.dy
			if nx != prevX || ny != prevY {
				nextX, nextY = nx, ny
				break
			}
		}

		v := getValue(grid, nextX, nextY)
		if v == '.' || v == '#' {
			return 0
		}

		prevX, prevY, x, y = x, y, nextX, nextY
		length++
		if x == startX && y == startY {
			return length
		}
	}
}

func solveGrid(grid [][]byte, traces int) [][]byte {
	for deduceTraces(grid) {
	}

	visited := make([][]bool, len(grid))
	for y := range grid {
		visited[y] = make([]bool, len(grid[y]))
	}
	for y := range grid {
		for x := range grid[y] {
			if visited[y][x] || grid[y][x] == '.' || grid[y][x] == '#' {
				continue
			}
			if n := loopLength(grid, x, y, visited); n > 0 {
				if n < traces {
					return nil
				}
				return grid
			}
		}
	}

	bestX, bestY := -1, -1
	var best []byte
	for y := range grid {
		for x := range grid[y] {
			if grid[y][x] != '.' {
				continue
			}
			values := findPossibleValues(grid, x, y)
			if len(values) == 0 {
				return nil
			}
			if best == nil || len(values) < len(best) {
				bestX, bestY, best = x, y, values
			}
		}
	}
	if best == nil {
		return nil
	}

	for _, v := range best {
		next := cloneGrid(grid)
		next[bestY][bestX] = v
		if res := solveGrid(next, traces); res != nil {
			return res
		}
	}

	return nil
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

	grid := parseInput(input)
	if solved := solveGrid(grid, countTraces(grid)); solved != nil {
		res = calculateTime(solved)
	}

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
