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

func partOne(file util.File) int {
	lines := file.AsLines()
	start := findStartingPoint(lines)

	dir1, dir2 := findStartingDirections(start, lines)
	pos1, pos2 := nextCoord(start, dir1), nextCoord(start, dir2)
	steps1, steps2 := 1, 1

	for {
		// fmt.Printf("pos1 is '%v' with '%c', pos2 is '%v' with '%c'\n", pos1, lines[pos1.Y][pos1.X], pos2, lines[pos2.Y][pos2.X])
		dir1, dir2 = nextDirection(lines[pos1.Y][pos1.X], dir1), nextDirection(lines[pos2.Y][pos2.X], dir2)
		pos1, pos2 = nextCoord(pos1, dir1), nextCoord(pos2, dir2)
		steps1, steps2 = steps1+1, steps2+1
		if pos1 == pos2 {
			break
		}
	}

	if steps1 > steps2 {
		return steps1
	}
	return steps2
}

func partTwo(file util.File) int {
	lines := file.AsLines()
	start := findStartingPoint(lines)

	dir1, dir2 := findStartingDirections(start, lines)
	pos1, pos2 := nextCoord(start, dir1), nextCoord(start, dir2)
	area := make(map[util.Point]bool)
	area[start] = true
	area[pos1] = true
	area[pos2] = true

	for {
		dir1, dir2 = nextDirection(lines[pos1.Y][pos1.X], dir1), nextDirection(lines[pos2.Y][pos2.X], dir2)
		pos1, pos2 = nextCoord(pos1, dir1), nextCoord(pos2, dir2)
		area[pos1] = true
		area[pos2] = true
		if pos1 == pos2 {
			break
		}
	}

	paths := make(map[util.Point]bool)
	for k, v := range area {
		paths[k] = v
	}

	// printMap(lines, area, len(lines[0]), len(lines))
	sum := 0
	for y := 0; y < len(lines); y++ {
		for x := 0; x < len(lines[0]); x++ {
			current := util.Point{
				X: x,
				Y: y,
			}
			if !area[current] {
				enclosedArea, isInner := enclosedAmount(current, area, paths, lines)
				if isInner {
					// fmt.Println("found inner!")
					sum += enclosedArea
				}
				// printMap(lines, area, len(lines[0]), len(lines))
			}
		}
	}
	return sum
}

func findStartingPoint(lines util.Lines) util.Point {
	for i, l := range lines {
		if j := strings.IndexByte(string(l), 'S'); j >= 0 {
			return util.Point{
				X: j,
				Y: i,
			}
		}
	}
	panic("couldn't find starting point")
}

type Direction int

const (
	North Direction = iota
	South
	West
	East
)

func findStartingDirections(start util.Point, pipes util.Lines) (Direction, Direction) {
	//assuming there is ony 2 possible directions from any starting point
	dir := make([]Direction, 2)
	i := 0
	if start.Y > 0 {
		n := pipes[start.Y-1][start.X]
		if n == '|' || n == '7' || n == 'F' {
			dir[i] = North
			i++
		}
	}
	if start.Y < len(pipes)-1 {
		s := pipes[start.Y+1][start.X]
		if s == '|' || s == 'L' || s == 'J' {
			dir[i] = South
			i++
		}
	}
	if start.X > 0 {
		w := pipes[start.Y][start.X-1]
		if w == '-' || w == 'F' || w == 'L' {
			dir[i] = West
			i++
		}
	}
	if start.X < len(pipes[0])-1 {
		e := pipes[start.Y][start.X+1]
		if e == '-' || e == '7' || e == 'J' {
			dir[i] = East
			i++
		}
	}
	return dir[0], dir[1]
}

func enclosedAmount(start util.Point, area map[util.Point]bool, paths map[util.Point]bool, ground util.Lines) (int, bool) {
	maxX, maxY := len(ground[0]), len(ground)
	queue := append([]util.Point{start}, start.NeighboursWithDiagonal(maxX, maxY)...)

	areaSize := 0
	isInner := true

	for len(queue) > 0 {
		current := queue[0]

		if !area[current] {
			area[current] = true
			if isInner && isPointInInnerArea(current, paths, ground) {
				isInner = false
			}
			areaSize++
			for _, n := range current.NeighboursWithDiagonal(maxX, maxY) {
				if !area[n] {
					queue = append(queue, n)
				}
			}
		}

		queue = queue[1:]
	}
	return areaSize, isInner
}

func isPointInInnerArea(p util.Point, paths map[util.Point]bool, ground util.Lines) bool {
	//if there is (in _any_ direction from the point) an odd amount of intersections with the path, we are inside the shape.
	//since this is testing on the x axis towards 0 only pipes that start above and go below the current y coordinate count as intersection
	//that means the following counts as intersection: "|", "L7" and "FJ" (with any amount of "-" in between)
	//in other words: for every pipe bend that goes north ('L' and 'J') and a corresponding pipe bend that goes south ('F', '7') we have a intersection.
	//if we count northward and southward bound pipe bends, the lower amount between these numbers, together with '|' pipes, is the amount of intersections.
	amount := 0
	northward, southward := 0, 0
	for x := 0; x < p.X; x++ {
		current := util.Point{
			X: x,
			Y: p.Y,
		}

		if paths[current] {
			currentGround := ground[p.Y][x]
			switch currentGround {
			case '|':
				amount++
			case '7':
				fallthrough
			case 'F':
				southward++
			case 'J':
				fallthrough
			case 'L':
				northward++
			}
		}
	}

	if northward > southward {
		amount += southward
	} else {
		amount += northward
	}
	return amount%2 == 0
}

func nextDirection(c byte, prev Direction) Direction {
	switch c {
	case '|':
		return prev
	case '-':
		return prev
	case 'L':
		if prev == South {
			return East
		}
		return North
	case 'J':
		if prev == South {
			return West
		}
		return North
	case '7':
		if prev == East {
			return South
		}
		return West
	case 'F':
		if prev == West {
			return South
		}
		return East
	default:
		panic("couldn't find path")
	}
}

func nextCoord(current util.Point, dir Direction) util.Point {
	switch dir {
	case North:
		return util.Point{
			X: current.X,
			Y: current.Y - 1,
		}
	case South:
		return util.Point{
			X: current.X,
			Y: current.Y + 1,
		}
	case East:
		return util.Point{
			X: current.X + 1,
			Y: current.Y,
		}
	case West:
		return util.Point{
			X: current.X - 1,
			Y: current.Y,
		}
	}
	panic("unreachable")
}

// for debugging purposes
func printMap(lines util.Lines, m map[util.Point]bool, maxX, maxY int) {
	fmt.Print("\n")
	for y, l := range lines {
		for x := range l {
			p := util.Point{
				X: x,
				Y: y,
			}
			if m[p] {
				fmt.Print("x")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Print("\n")
	}
	fmt.Print("\n")
}
