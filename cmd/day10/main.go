package main

import (
	"fmt"
	"strings"
)

type Point struct {
	x int
	y int
}

type Cell struct {
	pos         Point
	value       byte
	minDistance int
}

func parseMaze(input string) ([][]Cell, []Point) {
	maze := [][]Cell{}
	robots := []Point{}

	for line := range strings.SplitSeq(input, "\n") {
		row := make([]Cell, len(line))
		for i := range line {
			ch := line[i]
			row[i] = Cell{
				pos: Point{
					x: i,
					y: len(maze),
				},
				value:       ch,
				minDistance: -1,
			}

			if ch == '@' {
				robots = append(robots, Point{
					x: i,
					y: len(maze),
				})
			}
		}
		maze = append(maze, row)
	}

	return maze, robots
}

func cloneMaze(maze [][]Cell) [][]Cell {
	res := make([][]Cell, len(maze))

	for y := range maze {
		row := make([]Cell, len(maze[y]))
		copy(row, maze[y])
		res[y] = row
	}

	return res
}

func getCell(maze [][]Cell, x int, y int) *Cell {
	res := &Cell{
		pos: Point{
			x: x,
			y: y,
		},
		value:       '#',
		minDistance: -1,
	}

	if y < 0 || y >= len(maze) {
		return res
	}
	if x < 0 || x >= len(maze[y]) {
		return res
	}

	res = &maze[y][x]

	return res
}

func solveMaze(maze [][]Cell, robot Point) int {
	res := 0

	start := getCell(maze, robot.x, robot.y)
	start.minDistance = 0
	queue := []*Cell{start}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		neighbours := []*Cell{
			getCell(maze, cur.pos.x-1, cur.pos.y),
			getCell(maze, cur.pos.x+1, cur.pos.y),
			getCell(maze, cur.pos.x, cur.pos.y-1),
			getCell(maze, cur.pos.x, cur.pos.y+1),
		}

		for i := range neighbours {
			switch neighbours[i].value {
			case 'S':
				return cur.minDistance + 1
			case '.':
				if neighbours[i].minDistance < 0 {
					neighbours[i].minDistance = cur.minDistance + 1
					queue = append(queue, neighbours[i])
				}
			}
		}
	}

	return res
}

func solvePuzzle01(input string, isTest bool) {
	res := 1

	for m := range strings.SplitSeq(input, "\n\n") {
		maze, robots := parseMaze(m)
		mazeRes := 0
		for i := range robots {
			mazeRes += solveMaze(cloneMaze(maze), robots[i])
		}

		res *= mazeRes
	}

	if isTest {
		fmt.Printf("Test Day 10 Puzzle 01: %d\n", res)
	} else {
		fmt.Printf("Result Day 10 Puzzle 01: %d\n", res)
	}
}

func solvePuzzle02(input string, isTest bool) {
	res := 0

	if isTest {
		fmt.Printf("Test Day 10 Puzzle 02: %d\n", res)
	} else {
		fmt.Printf("Result Day 10 Puzzle 02: %d\n", res)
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
