package main

import (
	"fmt"
	"unicode"

	"github.com/jdrst/adventofgo/util"
)

func main() {
	fmt.Printf("First part: %v\n", partOne(util.ReadFile("input.txt")))
	fmt.Printf("Second part: %v\n", partTwo(util.ReadFile("input.txt")))
}

func partOne(file util.File) int {
	lines := file.AsLines()
	sum := 0
	coordMap := make(map[util.Point]rune)
	for i, line := range lines {
		for j, c := range line {
			if c != '.' {
				coordMap[util.Point{X: j, Y: i}] = c
			}
		}
	}

	for p, c := range coordMap {
		if !unicode.IsDigit(c) {
			visited := make(map[util.Point]bool)
			for _, n := range adjacentDigitsCoords(p, coordMap) {
				if visited[n] {
					continue
				}
				startingX := n.X
				for {
					startingX--
					if d, ok := coordMap[util.Point{X: startingX, Y: n.Y}]; !(ok && unicode.IsDigit(d)) {
						break
					}
				}
				num := 0
				for {
					startingX++
					currentCoord := util.Point{X: startingX, Y: n.Y}
					if d, ok := coordMap[currentCoord]; ok && unicode.IsDigit(d) {
						visited[currentCoord] = true
						num *= 10
						num += int(d) - '0'
					} else {
						break
					}
				}
				sum += num
			}
		}
	}

	return sum
}

func adjacentDigitsCoords(pos util.Point, coordMap map[util.Point]rune) []util.Point {
	res := make([]util.Point, 0)
	for _, p := range pos.NeighboursWithDiagonal(1000, 1000) {
		if c, ok := coordMap[p]; ok && unicode.IsDigit(c) {
			res = append(res, p)
		}
	}
	return res
}

func partTwo(file util.File) int {
	lines := file.AsLines()
	sum := 0
	coordMap := make(map[util.Point]rune)
	for i, line := range lines {
		for j, c := range line {
			if c != '.' {
				coordMap[util.Point{X: j, Y: i}] = c
			}
		}
	}

	for p, c := range coordMap {
		if c == '*' {
			nums := make([]int, 0)
			visited := make(map[util.Point]bool)
			for _, n := range adjacentDigitsCoords(p, coordMap) {
				if visited[n] {
					continue
				}
				startingX := n.X
				for {
					startingX--
					if d, ok := coordMap[util.Point{X: startingX, Y: n.Y}]; !(ok && unicode.IsDigit(d)) {
						break
					}
				}
				num := 0
				for {
					startingX++
					currentCoord := util.Point{X: startingX, Y: n.Y}
					if d, ok := coordMap[currentCoord]; ok && unicode.IsDigit(d) {
						visited[currentCoord] = true
						num *= 10
						num += int(d) - '0'
					} else {
						break
					}
				}
				nums = append(nums, num)
			}
			if len(nums) == 2 {
				sum += nums[0] * nums[1]
			}
		}
	}

	return sum
}
