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
	sum := 0
	for _, l := range lines {
		g := GameFrom(l)
		if g.minRed < 13 && g.minGreen < 14 && g.minBlue < 15 {
			sum += g.number
		}
	}

	return sum
}

func partTwo(file util.File) int {
	lines := file.AsLines()
	sum := 0
	for _, l := range lines {
		g := GameFrom(l)
		sum += g.minRed * g.minGreen * g.minBlue
	}

	return sum
}

func GameFrom(line util.Line) Game {
	var gameNum int
	gameAndHands := strings.Split(string(line), ":")
	fmt.Sscanf(gameAndHands[0], "Game %v", &gameNum)
	hands := handsFrom(gameAndHands[1])
	game := Game{number: gameNum}
	for _, h := range hands {
		game.AddHand(h)
	}
	return game
}

func handsFrom(cubes string) []string {
	return strings.Split(cubes, ";")
}

type Game struct {
	number   int
	minRed   int
	minGreen int
	minBlue  int
}

func (g *Game) AddHand(hand string) {
	hand = strings.TrimSpace(hand)
	cubes := strings.Split(hand, ",")
	var num int
	var color string
	for _, c := range cubes {
		fmt.Sscanf(strings.TrimSpace(c), "%v %v", &num, &color)
		switch color {
		case "green":
			g.SetGreen(num)
		case "blue":
			g.SetBlue(num)
		case "red":
			g.SetRed(num)
		}
	}
}

func (g *Game) SetRed(red int) {
	if red > g.minRed {
		g.minRed = red
	}
}

func (g *Game) SetGreen(green int) {
	if green > g.minGreen {
		g.minGreen = green
	}
}

func (g *Game) SetBlue(blue int) {
	if blue > g.minBlue {
		g.minBlue = blue
	}
}
