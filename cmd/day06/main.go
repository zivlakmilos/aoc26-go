package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Point struct {
	x int
	y int
}

func parseInput(input string) map[int]map[int]struct{} {
	res := map[int]map[int]struct{}{}

	for line := range strings.SplitSeq(input, "\n") {
		tmp := strings.Split(line, "-")
		left := tmp[0]
		right := tmp[1]

		a, _ := strconv.Atoi(left)
		for part := range strings.SplitSeq(right, ",") {
			b, _ := strconv.Atoi(part)
			if _, ok := res[a]; !ok {
				res[a] = map[int]struct{}{}
			}
			if _, ok := res[b]; !ok {
				res[b] = map[int]struct{}{}
			}
			res[a][b] = struct{}{}
			res[b][a] = struct{}{}
		}
	}

	return res
}

func bfs(adj map[int]map[int]struct{}, start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}

	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for n := range adj[v] {
			if _, ok := dist[n]; !ok {
				dist[n] = dist[v] + 1
				queue = append(queue, n)
			}
		}
	}

	return dist
}

func transform(p Point, swap bool, sx int, sy int) Point {
	if swap {
		p.x, p.y = p.y, p.x
	}
	return Point{x: sx * p.x, y: sy * p.y}
}

func solvePuzzle01(input string, isTest bool) {
	res := 0

	adj := parseInput(input)

	for len(adj) > 1 {
		ring := make([]int, 0, len(adj))
		for key, val := range adj {
			if len(val) < 4 {
				ring = append(ring, key)
			}
		}

		for _, n := range ring {
			for m := range adj[n] {
				delete(adj[m], n)
			}
			delete(adj, n)
		}
	}

	for node := range adj {
		res = node
	}

	if isTest {
		fmt.Printf("Test Day 06 Puzzle 01: %d\n", res)
	} else {
		fmt.Printf("Result Day 06 Puzzle 01: %d\n", res)
	}
}

func solvePuzzle02(input string, isTest bool) {
	res := Point{}

	targets := map[int]Point{1: {47, 30}, 2: {29, 59}, 3: {56, 35}}
	lookup := 2026
	if isTest {
		targets = map[int]Point{1: {11, 20}, 2: {10, 22}, 3: {12, 20}}
		lookup = 7
	}

	adj := parseInput(input)

	n1 := 0
	for n1*n1 < len(adj) {
		n1++
	}
	if n1*n1 != len(adj) {
		panic(fmt.Sprintf("error grid is not square: %d lights", len(adj)))
	}
	n1--

	corners := []int{}
	for node, neighbours := range adj {
		if len(neighbours) == 2 {
			corners = append(corners, node)
		}
	}
	if len(corners) != 4 {
		panic(fmt.Sprintf("error expected 4 corners, got %d", len(corners)))
	}

	d0 := bfs(adj, corners[0])
	cornerA := -1
	for _, c := range corners[1:] {
		if d0[c] == n1 {
			cornerA = c
			break
		}
	}
	dA := bfs(adj, cornerA)

	pos := func(v int) Point {
		return Point{
			x: (d0[v] - dA[v] + n1) / 2,
			y: (d0[v] + dA[v] - n1) / 2,
		}
	}

	for _, swap := range []bool{false, true} {
		for _, sx := range []int{1, -1} {
			for _, sy := range []int{1, -1} {
				p1 := transform(pos(1), swap, sx, sy)
				offset := Point{x: targets[1].x - p1.x, y: targets[1].y - p1.y}

				ok := true
				for _, id := range []int{2, 3} {
					p := transform(pos(id), swap, sx, sy)
					if p.x+offset.x != targets[id].x || p.y+offset.y != targets[id].y {
						ok = false
					}
				}
				if ok {
					p := transform(pos(lookup), swap, sx, sy)
					res = Point{x: p.x + offset.x, y: p.y + offset.y}
				}
			}
		}
	}

	if isTest {
		fmt.Printf("Test Day 06 Puzzle 02: %d,%d\n", res.x, res.y)
	} else {
		fmt.Printf("Result Day 06 Puzzle 02: %d,%d\n", res.x, res.y)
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
