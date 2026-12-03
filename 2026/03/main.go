package main

import (
	"fmt"

	"github.com/jdrst/adventofgo/util"
)

func main() {
	fmt.Printf("First part: %v\n", partOne(util.ReadFile("input.txt")))
	fmt.Printf("Second part: %v\n", partTwo(util.ReadFile("input.txt")))
}

func partOne(file util.File) int {
	lines := file.AsLines()
	trees := make(map[Coord]bool)
	maxX := len(lines[0])
	for y, l := range lines {
		for x, c := range l {
			if c == '#' {
				trees[Coord{
					x: x,
					y: y,
				}] = true
			}
		}
	}

	squares := 0
	for t := range trees {
		max := max(t.x, t.y)

		for w := 1; w < maxX-max; w++ {
			corners := t.SquareCornersFor(w)
			_, c1 := trees[corners[0]]
			_, c2 := trees[corners[1]]
			_, c3 := trees[corners[2]]
			if c1 && c2 && c3 {
				squares += 1
			}
		}
	}
	return squares
}

func partTwo(file util.File) int {
	lines := file.AsLines()
	trees := make(map[Coord]bool)
	maxY := len(lines)
	maxX := len(lines[0])
	for y, l := range lines {
		for x, c := range l {
			if c == '#' {
				trees[Coord{
					x: x,
					y: y,
				}] = true
			}
		}
	}

	squares := 0
	for t := range trees {
		for w := 1; w < max(maxX, maxY); w++ {
			corners := t.SquareCornersFor(w)
			rotations := RotationsFor(t, corners)
			for _, r := range rotations {
				_, c1 := trees[r[0]]
				_, c2 := trees[r[1]]
				_, c3 := trees[r[2]]
				if c1 && c2 && c3 {
					squares += 1
				}
			}
		}
	}
	return squares
}

type Coord struct {
	x, y int
}

func (c *Coord) SquareCornersFor(width int) (res [3]Coord) {
	res[0] = Coord{x: c.x + width, y: c.y}
	res[1] = Coord{x: c.x + width, y: c.y + width}
	res[2] = Coord{x: c.x, y: c.y + width}
	return res
}

// #...#
// .....
// .....
// .....
// #...#
//
// (0,0)(4,0)(4,4)(0,4)
//
// .#...
// ....# (-1,1)
// .....
// #.... (-1,-1)
// ...#. (-2,0)
//
// (0,0)(3,1)(2,4)(-1,3)
//
// ...#...
// .......
// .#...#. (-1,-1) (-1,1)
// .......
// ...#... (-2,0)
//
// (0,0)(2,2)(0,4)(-2,2)
//
// ...#...
// #...... (-1,-1)
// .......
// ....#.. (-1,1)
// .#..... (-2,0)
//
// (0,0)(1,3)(-2,4)(-3,1)
//
// #...#.
// ......
// ......
// ......
// #...#.
//
// (0,0)(0,4)(-4,4)(-4,0)
//

// .#... (1,0)
// ....# (4,1)
// .....
// #.... (0,3)
// ...#. (3,4)
func RotationsFor(origin Coord, points [3]Coord) [][3]Coord {
	res := make([][3]Coord, 0)
	dist := points[0].x - origin.x
	p1, p2, p3 := points[0], points[1], points[2]
	end := Coord{x: points[1].x - 2*dist, y: points[1].y}
	for p2 != end {
		res = append(res, [3]Coord{p1, p2, p3})
		p1 = Coord{p1.x - 1, p1.y + 1}
		p2 = Coord{p2.x - 2, p2.y}
		p3 = Coord{p3.x - 1, p3.y - 1}
	}
	return res
}
