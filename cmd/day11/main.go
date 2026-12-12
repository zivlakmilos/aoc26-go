package main

import (
	"fmt"
	"slices"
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

type Interval struct {
	lo int
	hi int
}

func countInputs(program string, target int) int {
	lines := strings.Split(program, "\n")
	values := []Interval{{target, target}}

	for _, line := range slices.Backward(lines) {
		var c, limit int
		lo, hi := -1<<60, 1<<60
		instruction, condition, _ := strings.Cut(line, " if ")
		isAdd := strings.HasPrefix(instruction, "acc = acc + ")
		if isAdd {
			fmt.Sscanf(instruction, "acc = acc + %d", &c)
		} else {
			fmt.Sscanf(instruction, "acc = %d - acc", &c)
		}
		if _, err := fmt.Sscanf(condition, "acc < %d", &limit); err == nil {
			hi = limit - 1
		} else if _, err := fmt.Sscanf(condition, "acc > %d", &limit); err == nil {
			lo = limit + 1
		}

		prev := []Interval{}
		for _, v := range values {
			from, to := v.lo-c, v.hi-c
			if !isAdd {
				from, to = c-v.hi, c-v.lo
			}
			prev = append(prev, Interval{max(from, lo), min(to, hi)})

			prev = append(prev, Interval{v.lo, min(v.hi, lo-1)})
			prev = append(prev, Interval{max(v.lo, hi+1), v.hi})
		}

		slices.SortFunc(prev, func(a, b Interval) int { return a.lo - b.lo })
		values = values[:0]
		for _, v := range prev {
			if v.lo > v.hi {
				continue
			}
			if n := len(values); n > 0 && v.lo <= values[n-1].hi+1 {
				values[n-1].hi = max(values[n-1].hi, v.hi)
			} else {
				values = append(values, v)
			}
		}
	}

	res := 0
	for _, v := range values {
		res += v.hi - v.lo + 1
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

	res = countInputs(input, 2026)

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
