package main

import (
	"fmt"
	"strconv"
	"strings"
)

func parseInput(input string) (string, int, int) {
	seed := ""
	start := 0
	length := 0

	lines := strings.Split(input, "\n")
	if len(lines) != 3 {
		panic("input requires 3 lines")
	}

	seed = strings.Split(lines[0], ": ")[1]
	start, _ = strconv.Atoi(strings.Split(lines[1], ": ")[1])
	length, _ = strconv.Atoi(strings.Split(lines[2], ": ")[1])

	return seed, start, length
}

func extendString(seed string, length int) string {
	var sb strings.Builder

	sb.WriteString(seed)
	n := 1
	for sb.Len() < length {
		tmp := sb.String()[n-1 : n+n-1]
		for i := range tmp {
			sb.WriteByte(tmp[len(tmp)-i-1])
		}
		n++
	}

	return sb.String()
}

func solvePuzzle01(input string, isTest bool) {
	res := ""

	seed, start, length := parseInput(input)
	extendedSeed := extendString(seed, start+length)
	res = extendedSeed[start-1 : start+length-1]

	if isTest {
		fmt.Printf("Test Day 08 Puzzle 01: %s\n", res)
	} else {
		fmt.Printf("Result Day 08 Puzzle 01: %s\n", res)
	}
}

func solvePuzzle02(input string, isTest bool) {
	res := 0

	if isTest {
		fmt.Printf("Test Day 08 Puzzle 02: %d\n", res)
	} else {
		fmt.Printf("Result Day 08 Puzzle 02: %d\n", res)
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
