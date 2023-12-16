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
	U Direction = iota
	R
	D
	L
)

type Light struct {
	Position  util.Point
	Direction Direction
}

func partOne(file util.File) int {
	grid := file.AsLines()

	light := Light{
		Position: util.Point{
			X: -1,
			Y: 0,
		},
		Direction: R,
	}

	energized := make(map[util.Point]bool, 0)
	visited := make(map[Light]bool, 0)

	followPaths(light, grid, visited, energized)

	return len(energized) - 1
}

func followPaths(start Light, grid util.Lines, visited map[Light]bool, energized map[util.Point]bool) {
	queue := make([]Light, 1)
	queue[0] = start

	for len(queue) > 0 {
		current := queue[0]
		next := current.next()
		if isInBounds(next.Position, grid) && !visited[current] {
			switch grid[next.Position.Y][next.Position.X] {
			case '.':
				break
			case '/':
				switch next.Direction {
				case U:
					next.Direction = R
				case D:
					next.Direction = L
				case L:
					next.Direction = D
				case R:
					next.Direction = U
				}
			case '\\':
				switch next.Direction {
				case U:
					next.Direction = L
				case D:
					next.Direction = R
				case L:
					next.Direction = U
				case R:
					next.Direction = D
				}
			case '|':
				switch next.Direction {
				case L, R:
					next.Direction = U
					other := next
					other.Direction = D
					queue = append(queue, other)
				}
			case '-':
				switch next.Direction {
				case U, D:
					next.Direction = L
					other := next
					other.Direction = R
					queue = append(queue, other)
				}
			default:
				panic(fmt.Sprintf("unknown tile %v", grid[next.Position.Y][next.Position.X]))
			}
			queue = append(queue, next)
		}
		queue = queue[1:]
		energized[current.Position] = true
		visited[current] = true
	}
}

func isInBounds(point util.Point, grid util.Lines) bool {
	return point.X >= 0 &&
		point.X < len(grid[0]) &&
		point.Y >= 0 &&
		point.Y < len(grid)
}

func (l Light) next() Light {
	nextPos := l.Position
	switch l.Direction {
	case U:
		nextPos.Y--
	case R:
		nextPos.X++
	case D:
		nextPos.Y++
	case L:
		nextPos.X--
	}
	return Light{
		Position:  nextPos,
		Direction: l.Direction,
	}
}

func partTwo(file util.File) int {
	grid := file.AsLines()

	light := Light{
		Position: util.Point{
			X: -1,
			Y: 0,
		},
		Direction: R,
	}
	max := 0

	for y := 0; y < len(grid); y++ {
		light.Position.Y = y
		energized := make(map[util.Point]bool, 0)
		visited := make(map[Light]bool, 0)
		followPaths(light, grid, visited, energized)

		e := len(energized) - 1
		if e > max {
			max = e
		}
	}

	light.Position.X = len(grid[0])
	light.Direction = L
	for y := 0; y < len(grid); y++ {
		light.Position.Y = y
		energized := make(map[util.Point]bool, 0)
		visited := make(map[Light]bool, 0)
		followPaths(light, grid, visited, energized)

		e := len(energized) - 1
		if e > max {
			max = e
		}
	}

	light.Position.Y = -1
	light.Direction = D
	for x := 0; x < len(grid[0]); x++ {
		light.Position.X = x
		energized := make(map[util.Point]bool, 0)
		visited := make(map[Light]bool, 0)
		followPaths(light, grid, visited, energized)

		e := len(energized) - 1
		if e > max {
			max = e
		}
	}

	light.Position.Y = len(grid)
	light.Direction = U
	for x := 0; x < len(grid[0]); x++ {
		light.Position.X = x
		energized := make(map[util.Point]bool, 0)
		visited := make(map[Light]bool, 0)
		followPaths(light, grid, visited, energized)

		e := len(energized) - 1
		if e > max {
			max = e
		}
	}

	return max
}

func (d Direction) String() string {
	switch d {
	case U:
		return "Up"
	case L:
		return "Left"
	case R:
		return "Right"
	case D:
		return "Down"
	}
	panic("unknown Direction")
}

func print(energized map[util.Point]bool, grid util.Lines) {
	sb := strings.Builder{}
	for y, l := range grid {
		for x := range l {
			if energized[util.Point{
				X: x,
				Y: y,
			}] {
				sb.WriteRune('#')
			} else {
				sb.WriteRune('.')
			}
		}
		fmt.Println(sb.String())
		sb.Reset()
	}
}
