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

func replaceStringDigits(lines util.Lines) util.Lines {
	res := make([]util.Line, len(lines))
	r := strings.NewReplacer("twone", "21", "eightwo", "82", "oneight", "18", "one", "1", "two", "2", "three", "3", "four", "4", "five", "5", "six", "6", "seven", "7", "eight", "8", "nine", "9")
	for i, line := range lines {
		res[i] = util.Line(r.Replace(string(line)))
	}
	return res
}

func getCalibrationValueFrom(line string) int {
	res := 0
	max := len(line)
	for i := 0; i < max; i++ {
		if line[i] > 47 && line[i] < 58 {
			res += int(line[i]) - 48
			break
		}
	}
	res *= 10
	for i := max - 1; i >= 0; i-- {
		if line[i] > 47 && line[i] < 58 {
			res += int(line[i]) - 48
			break
		}
	}
	return res
}
