package main

import (
	"fmt"
	"strconv"

	"github.com/jdrst/adventofgo/util"
)

func main() {
	fmt.Printf("First part: %v\n", partOne(util.ReadFile("input.txt")))
	fmt.Printf("Second part: %v\n", partTwo(util.ReadFile("input.txt")))
}

type Direction int

const (
	R Direction = iota
	D
	L
	U
)

func partOne(file util.File) int {
	lines := file.AsLines()

	var direction byte
	var amount int
	var color int

	perimeter := 0
	vertexes := make([]Vertex, len(lines)+1)
	vertexes[0] = Vertex{
		X: 0,
		Y: 0,
	}
	for i, line := range lines {
		fmt.Sscanf(string(line), "%c %d (#%x)", &direction, &amount, &color)

		vertexes[i+1] = vertexes[i].next(directionFrom(direction), amount)
		perimeter += amount
	}

	return areaInside(vertexes, perimeter)
}

func partTwo(file util.File) int {
	lines := file.AsLines()

	perimeter := 0
	vertexes := make([]Vertex, len(lines)+1)
	vertexes[0] = Vertex{
		X: 0,
		Y: 0,
	}
	for i, line := range lines {
		code := getCodeFrom(string(line))

		direction := (code << 60) >> 60
		amount := code >> 4
		vertexes[i+1] = vertexes[i].next(Direction(direction), int(amount))
		perimeter += int(amount)
	}

	return areaInside(vertexes, perimeter)
}

func getCodeFrom(line string) int64 {
	hexStr := line[len(line)-7 : len(line)-1] //remove trailing ')'
	val, err := strconv.ParseInt(hexStr, 16, 64)
	if err != nil {
		panic(fmt.Sprintf("can't convert hex '%v' to int", hexStr))
	}
	return val
}

type Vertex struct {
	X, Y int
}

func (v Vertex) next(d Direction, amt int) Vertex {
	res := Vertex{
		X: v.X,
		Y: v.Y,
	}
	switch d {
	case U:
		res.Y -= amt
	case D:
		res.Y += amt
	case L:
		res.X -= amt
	case R:
		res.X += amt
	}
	return res
}

func areaInside(vertexes []Vertex, perimeter int) int {
	sum := perimeter
	for i := 1; i < len(vertexes); i++ {
		v1 := vertexes[i-1]
		v2 := vertexes[i]
		sum += v1.X*v2.Y - v1.Y*v2.X
	}
	sum /= 2
	if sum < 0 {
		return sum*-1 + 1
	}
	//why +1?
	return sum + 1
}
func directionFrom(char byte) Direction {
	switch char {
	case 'U':
		return U
	case 'D':
		return D
	case 'R':
		return R
	case 'L':
		return L
	}
	panic("Unknown direction")
}
