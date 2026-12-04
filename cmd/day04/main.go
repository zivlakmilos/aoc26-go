package main

import (
	"fmt"
	"strings"
)

func findMinInstructions(barcode string) int {
	for p := 1; p <= len(barcode); p++ {
		valid := true

		for n := 0; n < p; n++ {
			var expected byte = '?'

			for i := n; i < len(barcode); i += p {
				ch := barcode[i]
				if ch == '?' {
					continue
				}

				if expected != '?' && ch != expected {
					valid = false
					break
				}

				expected = ch
			}

			if !valid {
				break
			}
		}

		if valid {
			return p
		}
	}

	return len(barcode)
}

func solvePuzzle01(input string, isTest bool) {
	res := 0

	for line := range strings.SplitSeq(input, "\n") {
		res += findMinInstructions(line)
	}

	if isTest {
		fmt.Printf("Test Day 04 Puzzle 01: %d\n", res)
	} else {
		fmt.Printf("Result Day 04 Puzzle 01: %d\n", res)
	}
}

func solvePuzzle02(input string, isTest bool) {
	res := 0

	input = strings.ReplaceAll(input, "\n", "")
	res = findMinInstructions(input)

	if isTest {
		fmt.Printf("Test Day 04 Puzzle 02: %d\n", res)
	} else {
		fmt.Printf("Result Day 04 Puzzle 02: %d\n", res)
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
