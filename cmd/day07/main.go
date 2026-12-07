package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type PointType int

const (
	PointTypeAt PointType = iota
	PointTypeBetween
	PointTypeFrom
)

type Point struct {
	pointType PointType

	x int
	y int

	resolved bool
	between  struct {
		a string
		b string
	}
	from struct {
		name string
		x    int
		y    int
	}
}

func calcPoint(points map[string]*Point, target string) bool {
	point, ok := points[target]
	if !ok {
		return false
	}
	if point.resolved {
		return true
	}

	switch point.pointType {
	case PointTypeAt:
		return true
	case PointTypeBetween:
		a, okA := points[point.between.a]
		b, okB := points[point.between.b]
		if !okA || !okB {
			return false
		}
		if !a.resolved || !b.resolved {
			return false
		}

		point.x = (a.x + b.x) / 2
		point.y = (a.y + b.y) / 2

		return true
	case PointTypeFrom:
		from, ok := points[point.from.name]
		if !ok {
			return false
		}
		if !from.resolved {
			return false
		}

		point.x = from.x + point.from.x
		point.y = from.y + point.from.y
		return true
	}

	return false
}

func parseInput(input string) map[string]*Point {
	res := map[string]*Point{}

	depends := map[string][]string{}
	for line := range strings.SplitSeq(input, "\n") {
		cols := strings.Split(line, " ")
		name := cols[0]

		point := &Point{}
		res[name] = point

		switch cols[2] {
		case "at":
			coords := strings.Split(cols[3], ",")
			point.pointType = PointTypeAt
			point.x, _ = strconv.Atoi(coords[0])
			point.y, _ = strconv.Atoi(coords[1])
			point.resolved = true
		case "between":
			point.pointType = PointTypeBetween

			point.between.a = cols[3]
			point.between.b = cols[5]
			point.resolved = calcPoint(res, name)

			if !point.resolved {
				depends[point.between.a] = append(depends[point.between.a], name)
				depends[point.between.b] = append(depends[point.between.b], name)
			}
		default:
			from := cols[4]
			coords := strings.Split(cols[2], ",")

			point.pointType = PointTypeFrom
			point.from.name = from
			point.from.x, _ = strconv.Atoi(coords[0])
			point.from.y, _ = strconv.Atoi(coords[1])
			point.resolved = calcPoint(res, name)

			if !point.resolved {
				depends[point.from.name] = append(depends[point.from.name], name)
			}
		}

		if point.resolved {
			queue := make([]string, len(depends[name]))
			copy(queue, depends[name])

			for len(queue) > 0 {
				name := queue[0]
				p := res[name]
				p.resolved = calcPoint(res, name)
				if p.resolved {
					queue = append(queue, depends[name]...)
				}
				queue = queue[1:]
			}
		}
	}

	return res
}

func parseCoords(s string) (float64, float64) {
	coords := strings.Split(s, ",")
	x, _ := strconv.Atoi(coords[0])
	y, _ := strconv.Atoi(coords[1])
	return float64(x), float64(y)
}

func parseRows(input string) []map[string]float64 {
	rows := []map[string]float64{}

	for line := range strings.SplitSeq(input, "\n") {
		cols := strings.Split(line, " ")
		row := map[string]float64{}

		switch cols[2] {
		case "at":
			row[cols[0]] += 1
			row["=x"], row["=y"] = parseCoords(cols[3])
		case "between":
			row[cols[0]] += 2
			row[cols[3]] -= 1
			row[cols[5]] -= 1
		default:
			row[cols[0]] += 1
			row[cols[4]] -= 1
			row["=x"], row["=y"] = parseCoords(cols[2])
		}

		rows = append(rows, row)
	}

	return rows
}

func solve(rows []map[string]float64, target string) (int, int, bool) {
	for i, row := range rows {
		pivot := ""
		for name := range row {
			if name[0] != '=' {
				pivot = name
				break
			}
		}
		if pivot == "" {
			continue
		}

		p := row[pivot]
		for name := range row {
			row[name] /= p
		}

		for j, other := range rows {
			f, ok := other[pivot]
			if j == i || !ok {
				continue
			}
			for name, v := range row {
				other[name] -= f * v
				if math.Abs(other[name]) < 1e-9 {
					delete(other, name)
				}
			}
		}
	}

	for _, row := range rows {
		_, ok := row[target]
		unknowns := len(row)
		for _, k := range []string{"=x", "=y"} {
			if _, has := row[k]; has {
				unknowns--
			}
		}
		if ok && unknowns == 1 {
			return int(math.Round(row["=x"])), int(math.Round(row["=y"])), true
		}
	}

	return 0, 0, false
}

func solvePuzzle01(input string, isTest bool) {
	res := &Point{}

	points := parseInput(input)
	res = points["SHOVEL"]

	if isTest {
		fmt.Printf("Test Day 07 Puzzle 01: %d,%d\n", res.x, res.y)
	} else {
		fmt.Printf("Result Day 07 Puzzle 01: %d,%d\n", res.x, res.y)
	}
}

func solvePuzzle02(input string, isTest bool) {
	x, y, _ := solve(parseRows(input), "X")

	if isTest {
		fmt.Printf("Test Day 07 Puzzle 02: N/A\n")
	} else {
		fmt.Printf("Result Day 07 Puzzle 02: %d,%d\n", x, y)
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
