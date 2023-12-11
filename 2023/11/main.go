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

	rows, cols := expandingRowsAndCols(universe)
	galaxies := galaxyPositionsWithExpandedRowsAndColsFor(universe, rows, cols, 2)

	return sumOfShortestPaths(galaxies)
}

func partTwo(file util.File, multiplier int) int {
	universe := file.AsLines()

	rows, cols := expandingRowsAndCols(universe)
	galaxies := galaxyPositionsWithExpandedRowsAndColsFor(universe, rows, cols, multiplier)

	return sumOfShortestPaths(galaxies)
}

func galaxyPositionsWithExpandedRowsAndColsFor(universe util.Lines, rows, cols []int, multiplier int) []util.Point {
	res := make([]util.Point, 0)
	for y, l := range universe {
		for x, c := range l {
			if c == '#' {
				position :=
					util.Point{
						X: x,
						Y: y,
					}
				for _, r := range rows {
					if r < y {
						position.Y += multiplier - 1
					}
				}
				for _, c := range cols {
					if c < x {
						position.X += multiplier - 1
					}
				}
				res = append(res, position)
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
