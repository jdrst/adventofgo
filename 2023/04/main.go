package main

import (
	"fmt"
	"strconv"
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
		c := CardFrom(l)
		sum += c.Points()
	}
	return sum
}

func partTwo(file util.File) int {
	lines := file.AsLines()

	games := make(map[int]int, len(lines))
	cards := make([]int, len(lines))

	for i, l := range lines {
		c := CardFrom(l)
		games[c.GameNumber] = c.MatchingNumbers()
		cards[i] = c.GameNumber
	}

	sum := 0
	for len(cards) > 0 {
		current := cards[0]
		for i := 1; i <= games[current]; i++ {
			cards = append(cards, current+i)
		}
		sum++
		cards = cards[1:]
	}

	return sum
}

type Card struct {
	GameNumber     int
	WinningNumbers []int
	DrawnNumbers   []int
}

func CardFrom(line util.Line) Card {
	s := strings.Split(string(line), "|")

	g := strings.Split(s[0], ":")
	gnr, err := strconv.Atoi(strings.Fields(g[0])[1])
	if err != nil {
		fmt.Println(err)
	}
	dns := strings.Fields(g[1])

	dn := make([]int, len(dns))
	for i, sn := range dns {
		n, err := strconv.Atoi(sn)
		if err != nil {
			fmt.Println(err)
		}
		dn[i] = n
	}

	wns := strings.Fields(s[1])
	wn := make([]int, len(wns))
	for i, sn := range wns {
		n, err := strconv.Atoi(sn)
		if err != nil {
			fmt.Println(err)
		}
		wn[i] = n
	}

	return Card{GameNumber: gnr, WinningNumbers: wn, DrawnNumbers: dn}
}

func (c *Card) Points() int {
	hits := c.MatchingNumbers()

	if hits == 0 {
		return 0
	}

	return 1 << (hits - 1)
}

func (c *Card) MatchingNumbers() int {
	hits := 0

	for _, dn := range c.DrawnNumbers {
		for _, wn := range c.WinningNumbers {
			if dn == wn {
				hits++
			}
		}
	}

	return hits
}
