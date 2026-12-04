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
	sum := 0
	for _, l := range lines {
		sum += findMin(string(l))
	}
	return sum
}

func partTwo(file util.File) int {
	bc := string(file.WithoutLinebreaks())
	return findMin(bc)
}

func findMin(bc string) int {
	s := 1
next:
	for {
		cand := bc[:s]
		for i, c := range cand {
			j := s
			for pos := i + j; pos < len(bc); pos += s {
				o := bc[pos]
				if o != '?' && o != byte(c) {
					if c == '?' {
						c = rune(o)
						continue
					}
					s = j + 1
					continue next
				}
			}
		}
		return s
	}
}
