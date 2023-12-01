package main

import (
	"fmt"
	"github.com/jdrst/adventofgo/util"
	"strings"
)

func main() {
	f := util.ReadFile("input.txt")
	lines := f.AsLines()
	fmt.Printf("First part: %v\n", sumCalibrationValuesFrom(lines))
	fmt.Printf("Second part: %v\n", sumCalibrationValuesFrom(replaceStringDigits(lines)))
}

func sumCalibrationValuesFrom(lines util.Lines) int {
	sum := 0
	for _, line := range lines {
		v := getCalibrationValueFrom(string(line))
		sum += v
	}
	return sum
}

var digitStrings = [9]string{"one", "two", "three", "four", "five", "six", "seven", "eight", "nine"}

func replaceStringDigits(lines util.Lines) util.Lines {
	res := make([]util.Line, len(lines))
	for i, line := range lines {
		res[i] = line
		for {
			if isDigit(line[0]) {
				break
			}
			for j, pf := range digitStrings {
				if strings.HasPrefix(string(line), pf) {
					res[i] = util.Line(strings.Replace(string(line), pf, fmt.Sprint(j+1), 1))
					goto fromEnd
				}
			}
			line = line[1:]
		}
	fromEnd:
		for {
			if isDigit(line[len(line)-1]) {
				break
			}
			for j, pf := range digitStrings {
				if strings.HasSuffix(string(line), pf) {
					res[i] = util.Line(strings.TrimRight(string(res[i]), pf))
					res[i] += util.Line(fmt.Sprint(j + 1))
					goto next
				}
			}
			line = line[:len(line)-1]
		}
	next:
	}
	return res
}

func isDigit(char byte) bool {
	return char > 47 && char < 58
}

func getCalibrationValueFrom(line string) int {
	res := 0
	max := len(line)
	for i := 0; i < max; i++ {
		if isDigit(line[i]) {
			res += int(line[i]) - 48
			break
		}
	}
	res *= 10
	for i := max - 1; i >= 0; i-- {
		if isDigit(line[i]) {
			res += int(line[i]) - 48
			break
		}
	}
	return res
}
