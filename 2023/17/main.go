package main

import (
	"fmt"
	"math"

	"github.com/jdrst/adventofgo/util"
)

func main() {
	fmt.Printf("First part: %v\n", partOne(util.ReadFile("input.txt")))
	fmt.Printf("Second part: %v\n", partTwo(util.ReadFile("input.txt")))
}

type Direction int

const (
	N Direction = iota
	E
	S
	W
)

type PathSegment struct {
	position         Point
	direction        Direction
	straightSegments int
}

type Point struct {
	X, Y int
}

func partOne(file util.File) int {
	lines := file.AsLines()

	queue := make([]PathSegment, 2)
	startEast := PathSegment{
		position:         Point{X: 0, Y: 0},
		direction:        E,
		straightSegments: 1,
	}
	startSouth := PathSegment{
		position:         Point{X: 0, Y: 0},
		direction:        S,
		straightSegments: 1,
	}
	queue[0] = startEast
	queue[1] = startSouth

	visited := make(map[PathSegment]int, 0)
	best := math.MaxInt

	for len(queue) > 0 {
		current := queue[0]

		for _, n := range current.position.Neighbours(len(lines[0])-1, len(lines)-1) {
			if current.direction.IsOppositeOf(n.direction) ||
				current.straightSegments > 1 && current.direction == n.direction {
				//can't. would be the 4th straight step or a 180 degree turn
				continue
			}

			weight := visited[current] + util.ToInt(string(lines[n.point.Y][n.point.X]))
			if n.point.X == len(lines[0])-1 && n.point.Y == len(lines)-1 {
				if weight < best {
					best = weight
				}
				continue
			}

			segments := 0
			if current.direction == n.direction {
				segments += current.straightSegments + 1
			}

			next := PathSegment{
				position:         n.point,
				direction:        n.direction,
				straightSegments: segments,
			}

			if w, ok := visited[next]; ok {
				if w > weight {
					visited[next] = weight
					queue = append(queue, next)
				}
			} else {
				visited[next] = weight
				if weight < best {
					queue = append(queue, next)
				}
			}
		}
		queue = queue[1:]
	}

	return best
}

func partTwo(file util.File) int {
	lines := file.AsLines()

	queue := make([]PathSegment, 2)
	startEast := PathSegment{
		position:         Point{X: 0, Y: 0},
		direction:        E,
		straightSegments: 1,
	}
	startSouth := PathSegment{
		position:         Point{X: 0, Y: 0},
		direction:        S,
		straightSegments: 1,
	}
	queue[0] = startEast
	queue[1] = startSouth

	visited := make(map[PathSegment]int, 0)
	best := math.MaxInt

	for len(queue) > 0 {
		current := queue[0]

		for _, n := range current.position.Neighbours(len(lines[0])-1, len(lines)-1) {
			if current.direction.IsOppositeOf(n.direction) ||
				current.straightSegments < 3 && current.direction != n.direction ||
				current.straightSegments > 8 && current.direction == n.direction {
				//can't. would be the 10th straight step, a turn before 4 steps, or a 180 degree turn
				continue
			}

			weight := visited[current] + util.ToInt(string(lines[n.point.Y][n.point.X]))
			if n.point.X == len(lines[0])-1 && n.point.Y == len(lines)-1 {
				if weight < best {
					best = weight
				}
				continue
			}

			segments := 0
			if current.direction == n.direction {
				segments += current.straightSegments + 1
			}

			next := PathSegment{
				position:         n.point,
				direction:        n.direction,
				straightSegments: segments,
			}

			if w, ok := visited[next]; ok {
				if w > weight {
					visited[next] = weight
					queue = append(queue, next)
				}
			} else {
				visited[next] = weight
				if weight < best {
					queue = append(queue, next)
				}
			}
		}
		queue = queue[1:]
	}

	return best
}

type PointWithDirection struct {
	point     Point
	direction Direction
}

func (n *Point) Neighbours(maxX, maxY int) []PointWithDirection {
	res := make([]PointWithDirection, 0)
	if n.X > 0 {
		res = append(res, PointWithDirection{point: Point{n.X - 1, n.Y}, direction: W})
	}
	if n.X < maxX {
		res = append(res, PointWithDirection{point: Point{n.X + 1, n.Y}, direction: E})
	}
	if n.Y > 0 {
		res = append(res, PointWithDirection{point: Point{n.X, n.Y - 1}, direction: N})
	}
	if n.Y < maxY {
		res = append(res, PointWithDirection{point: Point{n.X, n.Y + 1}, direction: S})
	}
	return res
}

func (d Direction) String() string {
	switch d {
	case N:
		return "North"
	case S:
		return "South"
	case W:
		return "West"
	case E:
		return "East"
	}
	panic("unknown direction")
}

func (d Direction) IsOppositeOf(other Direction) bool {
	switch d {
	case N:
		return other == S
	case S:
		return other == N
	case W:
		return other == E
	case E:
		return other == W
	}
	panic("unknown direction")
}
