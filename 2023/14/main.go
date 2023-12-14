package main

import (
	"fmt"
	"strings"

	"github.com/jdrst/adventofgo/util"
)

func main() {
	fmt.Printf("First part: %v\n", partOne(util.ReadFile("input.txt")))
	fmt.Printf("Second part: %v\n", partTwo(util.ReadFile("input.txt")))
}

type Direction int

const (
	North Direction = iota
	West
	South
	East
)

func partOne(file util.File) int {
	lines := file.AsLines()
	rocks := make([][]byte, len(lines))
	for i, l := range lines {
		rocks[i] = []byte(l)
	}

	tilt(rocks, North)

	return loadFor(rocks)
}

func partTwo(file util.File) int {
	lines := file.AsLines()
	rocks := make([][]byte, len(lines))
	for i, l := range lines {
		rocks[i] = []byte(l)
	}

	maxCycles := 1_000_000_000
	memo := make(map[string]int, 0)
	cycles := 0
	for cycles < maxCycles {
		tilt(rocks, North)
		tilt(rocks, West)
		tilt(rocks, South)
		tilt(rocks, East)
		cycles++
		if c, ok := memo[fmt.Sprint(rocks)]; ok {
			if cycles < maxCycles-c {
				cycles += (maxCycles - (c + cycles))
			}
		} else {
			memo[fmt.Sprint(rocks)] = cycles
		}
	}

	return loadFor(rocks)
}

func loadFor(rocks [][]byte) int {
	res := 0
	for i, l := range rocks {
		cnt := strings.Count(string(l), "O")
		res += cnt * (len(rocks) - i)
	}
	return res
}

func tilt(rocks [][]byte, d Direction) {
	switch d {
	case North:
		tiltNorth(rocks)
	case South:
		tiltSouth(rocks)
	case East:
		tiltEast(rocks)
	case West:
		tiltWest(rocks)
	}
}

func tiltNorth(rocks [][]byte) {
	for x := 0; x < len(rocks[0]); x++ {
		for y := 1; y < len(rocks); y++ {
			if rocks[y][x] == 'O' {
				n := y - 1
				for n >= 0 && rocks[n][x] == '.' {
					n--
				}
				rocks[y][x] = '.'
				rocks[n+1][x] = 'O'
			}
		}
	}
}

func tiltSouth(rocks [][]byte) {
	for x := len(rocks[0]) - 1; x >= 0; x-- {
		for y := len(rocks) - 2; y >= 0; y-- {
			if rocks[y][x] == 'O' {
				n := y + 1
				for n < len(rocks) && rocks[n][x] == '.' {
					n++
				}
				rocks[y][x] = '.'
				rocks[n-1][x] = 'O'
			}
		}
	}
}

func tiltEast(rocks [][]byte) {
	for y := 0; y < len(rocks); y++ {
		for x := len(rocks[0]) - 2; x >= 0; x-- {
			if rocks[y][x] == 'O' {
				n := x + 1
				for n < len(rocks[0]) && rocks[y][n] == '.' {
					n++
				}
				rocks[y][x] = '.'
				rocks[y][n-1] = 'O'
			}
		}
	}
}

func tiltWest(rocks [][]byte) {
	for y := 0; y < len(rocks); y++ {
		for x := 1; x < len(rocks[0]); x++ {
			if rocks[y][x] == 'O' {
				n := x - 1
				for n >= 0 && rocks[y][n] == '.' {
					n--
				}
				rocks[y][x] = '.'
				rocks[y][n+1] = 'O'
			}
		}
	}
}

func print(rocks [][]byte) {
	for _, l := range rocks {
		fmt.Println(string(l))
	}
}
