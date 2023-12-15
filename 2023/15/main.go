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

type Lens struct {
	label       string
	focalLength int
}

func partOne(file util.File) int {
	steps := strings.Split(string(file), ",")

	sum := 0
	for _, s := range steps {
		sum += HASH(s)
	}
	return sum
}

func partTwo(file util.File) int {
	steps := strings.Split(string(file), ",")

	boxes := make(map[int][]Lens, 256)
	for _, s := range steps {

		//parse operation
		var label string
		var operation byte
		var focalLength int
		if s[len(s)-1] == '-' {
			label = s[:len(s)-1]
			operation = '-'
		} else {
			current := strings.Split(s, "=")
			label = current[0]
			operation = '='
			focalLength = util.ToInt(current[1])
		}

		//execute operation
		boxNr := HASH(label)
		box := boxes[boxNr]
		lensPos := lensPosition(box, label)
		switch operation {
		case '-':
			if lensPos >= 0 {
				box = append(box[:lensPos], box[lensPos+1:]...)
			}
		case '=':
			lens := Lens{
				label:       label,
				focalLength: focalLength,
			}
			if lensPos >= 0 {
				box[lensPos] = lens
			} else {
				box = append(box, lens)
			}
		}
		boxes[boxNr] = box
	}

	sum := 0
	for nr, box := range boxes {
		sum += focusingPowerFor(box, nr)
	}
	return sum
}

func lensPosition(box []Lens, label string) int {
	for i, l := range box {
		if l.label == label {
			return i
		}
	}
	return -1
}

func focusingPowerFor(box []Lens, nr int) int {
	sum := 0
	for s, l := range box {
		sum += (1 + nr) * (s + 1) * l.focalLength
	}
	return sum
}

func HASH(s string) int {
	res := 0
	for _, c := range s {
		res += int(c)
		res *= 17
		res %= 256
	}
	return res
}
