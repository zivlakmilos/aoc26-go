package main

import (
	"fmt"
	"strconv"
	"strings"
)

/*
*
	return `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`
*/

func calculateLine(line string, acc int) int {
	instruction := strings.Split(strings.Split(line, " = ")[1], " if ")

	sep := " - "
	if strings.Contains(instruction[0], "+") {
		sep = " + "
	}

	operands := strings.Split(instruction[0], sep)
	a := 0
	b := 0
	if operands[0] == "acc" {
		a = acc
	} else {
		a, _ = strconv.Atoi(operands[0])
	}
	if operands[1] == "acc" {
		b = acc
	} else {
		b, _ = strconv.Atoi(operands[1])
	}

	if len(instruction) > 1 {
		sep := " > "
		if strings.Contains(instruction[1], "<") {
			sep = " < "
		}

		operands := strings.Split(instruction[1], sep)
		a := 0
		b := 0
		if operands[0] == "acc" {
			a = acc
		} else {
			a, _ = strconv.Atoi(operands[0])
		}
		if operands[1] == "acc" {
			b = acc
		} else {
			b, _ = strconv.Atoi(operands[1])
		}

		if sep == " > " {
			if a <= b {
				return acc
			}
		} else {
			if a >= b {
				return acc
			}
		}
	}

	if sep == " + " {
		return a + b
	} else {
		return a - b
	}
}

func calculateProgram(program string, acc int) int {
	res := acc

	for line := range strings.SplitSeq(program, "\n") {
		res = calculateLine(line, res)
	}

	return res
}

func solvePuzzle01(input string, isTest bool) {
	res := 0

	res = calculateProgram(input, 2026)

	if isTest {
		fmt.Printf("Test Day 11 Puzzle 01: %d\n", res)
	} else {
		fmt.Printf("Result Day 11 Puzzle 01: %d\n", res)
	}
}

func solvePuzzle02(input string, isTest bool) {
	res := 0

	if isTest {
		fmt.Printf("Test Day 11 Puzzle 02: %d\n", res)
	} else {
		fmt.Printf("Result Day 11 Puzzle 02: %d\n", res)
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
