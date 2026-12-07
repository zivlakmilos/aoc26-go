package main

import (
	"fmt"
	"strconv"
	"strings"
)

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
	res := 0

	if isTest {
		fmt.Printf("Test Day 06 Puzzle 02: %d\n", res)
	} else {
		fmt.Printf("Result Day 06 Puzzle 02: %d\n", res)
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
