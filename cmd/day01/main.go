package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type KV struct {
	Key   int
	Value int
}

func solvePuzzle01(input string, isTest bool) {
	count := map[int]int{}

	for line := range strings.SplitSeq(input, "\n") {
		key, _ := strconv.Atoi(line)
		count[key]++
	}

	kvList := make([]KV, 0, len(count))
	for key, val := range count {
		kvList = append(kvList, KV{
			Key:   key,
			Value: val,
		})
	}

	slices.SortFunc(kvList, func(a KV, b KV) int {
		return b.Value - a.Value
	})

	res := kvList[0].Key * kvList[1].Key * kvList[2].Key
	if isTest {
		fmt.Printf("Test Day 01 Puzzle 01: %d\n", res)
	} else {
		fmt.Printf("Result Day 01 Puzzle 01: %d\n", res)
	}
}

func solvePuzzle02(input string, isTest bool) {
	count := map[int]int{}

	for line := range strings.SplitSeq(input, "\n") {
		key, _ := strconv.Atoi(line)
		count[key]++
	}

	kvList := make([]KV, 0, len(count))
	for key, val := range count {
		kvList = append(kvList, KV{
			Key:   key,
			Value: val,
		})
	}

	slices.SortFunc(kvList, func(a KV, b KV) int {
		return a.Value - b.Value
	})

	res := kvList[0].Key * kvList[1].Key * kvList[2].Key
	if isTest {
		fmt.Printf("Test Day 01 Puzzle 02: %d\n", res)
	} else {
		fmt.Printf("Result Day 01 Puzzle 02: %d\n", res)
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
