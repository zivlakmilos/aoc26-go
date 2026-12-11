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

var directions = []Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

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

func shelterDistances(maze [][]Cell) map[Point]int {
	dist := map[Point]int{}
	queue := []Point{}

	for y := range maze {
		for x := range maze[y] {
			if maze[y][x].value == 'S' {
				dist[Point{x, y}] = 0
				queue = append(queue, Point{x, y})
			}
		}
	}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range directions {
			next := Point{cur.x + d.x, cur.y + d.y}
			if _, ok := dist[next]; ok || getCell(maze, next.x, next.y).value == '#' {
				continue
			}
			dist[next] = dist[cur] + 1
			queue = append(queue, next)
		}
	}

	return dist
}

func moveRobots(maze [][]Cell, robots []Point, d Point) []Point {
	res := make([]Point, len(robots))

	for i, r := range robots {
		res[i] = r
		if getCell(maze, r.x+d.x, r.y+d.y).value != '#' {
			res[i] = Point{r.x + d.x, r.y + d.y}
		}
	}

	return res
}

func solveBroadcast(maze [][]Cell, robots []Point) int {
	dist := shelterDistances(maze)

	estimate := func(robots []Point) int {
		res := 0
		for _, r := range robots {
			res = max(res, dist[r])
		}
		return res
	}

	steps := map[string]int{fmt.Sprint(robots): 0}
	queue := [][][]Point{}
	push := func(f int, robots []Point) {
		for len(queue) <= f {
			queue = append(queue, nil)
		}
		queue[f] = append(queue[f], robots)
	}
	push(estimate(robots), robots)

	for f := 0; f < len(queue); f++ {
		for len(queue[f]) > 0 {
			cur := queue[f][len(queue[f])-1]
			queue[f] = queue[f][:len(queue[f])-1]

			s := steps[fmt.Sprint(cur)]
			if s+estimate(cur) != f {
				continue
			}
			if estimate(cur) == 0 {
				return s
			}

			for _, d := range directions {
				next := moveRobots(maze, cur, d)
				key := fmt.Sprint(next)
				if old, ok := steps[key]; ok && old <= s+1 {
					continue
				}
				steps[key] = s + 1
				push(s+1+estimate(next), next)
			}
		}
	}

	return -1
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
	res := 1

	for m := range strings.SplitSeq(input, "\n\n") {
		maze, robots := parseMaze(m)
		res *= solveBroadcast(maze, robots)
	}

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
