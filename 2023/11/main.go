package main

import (
	"fmt"
	"strings"

	"github.com/jdrst/adventofgo/util"
)

func main() {
	fmt.Printf("First part: %v\n", partOne(util.ReadFile("input.txt")))
	fmt.Printf("Second part: %v\n", partTwo(util.ReadFile("input.txt"), 1_000_000))
}

func partOne(file util.File) int {
	universe := file.AsLines()

	universe = expand(universe)
	galaxies := galaxyPositionsFor(universe)

	return sumOfShortestPaths(galaxies)
}

func partTwo(file util.File, multiplier int) int {
	universe := file.AsLines()

	rows, cols := expandingRowsAndCols(universe)
	galaxies := galaxyPositionsFor(universe)

	return sumOfShortestPathsWithMultiplier(galaxies, rows, cols, multiplier)
}

func galaxyPositionsFor(universe util.Lines) []util.Point {
	res := make([]util.Point, 0)
	for y, l := range universe {
		for x, c := range l {
			if c == '#' {
				res = append(res, util.Point{
					X: x,
					Y: y,
				})
			}
		}
	}
	return res
}

func sumOfShortestPaths(galaxies []util.Point) int {
	sum := 0
	for i, g1 := range galaxies {
		for _, g2 := range galaxies[i+1:] {
			sum += util.ManhattanDistance(g1, g2)
		}
	}
	return sum
}

func sumOfShortestPathsWithMultiplier(galaxies []util.Point, rows, cols []int, multiplier int) int {
	sum := 0
	for i, g1 := range galaxies {
		for _, g2 := range galaxies[i+1:] {
			expg1 := g1
			expg2 := g2
			for _, r := range rows {
				if isBetween(r, g1.Y, g2.Y) {
					expg2.Y += multiplier - 1
				}
				if isBetween(r, g2.Y, g1.Y) {
					expg1.Y += multiplier - 1
				}
			}
			for _, c := range cols {
				if isBetween(c, g1.X, g2.X) {
					expg2.X += multiplier - 1
				}
				if isBetween(c, g2.X, g1.X) {
					expg1.X += multiplier - 1
				}
			}
			sum += util.ManhattanDistance(expg1, expg2)
		}
	}
	return sum
}

func isBetween(value, lower, upper int) bool {
	return value > lower && value < upper
}

func expand(universe util.Lines) util.Lines {
	for i := 0; i < len(universe); i++ {
		if strings.ContainsRune(string(universe[i]), '#') {
			continue
		}
		universe = append(universe[:i+1], universe[i:]...)
		i++
	}

next:
	for i := 0; i < len(universe[0]); i++ {
		for j := 0; j < len(universe); j++ {
			if universe[j][i] != '.' {
				continue next
			}
		}
		for j, line := range universe {
			universe[j] = util.Line(append([]byte(line[:i+1]), line[i:]...))
		}
		i++
	}
	return universe
}

func expandingRowsAndCols(universe util.Lines) ([]int, []int) {
	rows := make([]int, 0)
	cols := make([]int, 0)
	for i := 0; i < len(universe); i++ {
		if strings.ContainsRune(string(universe[i]), '#') {
			continue
		}
		rows = append(rows, i)
	}

next:
	for i := 0; i < len(universe[0]); i++ {
		for j := 0; j < len(universe); j++ {
			if universe[j][i] != '.' {
				continue next
			}
		}
		cols = append(cols, i)
	}
	return rows, cols
}
