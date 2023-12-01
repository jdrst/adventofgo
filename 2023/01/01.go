package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	lines := readInput()
	fmt.Println(sumCalibrationValuesFrom(lines))
	fmt.Println(sumCalibrationValuesFrom(replaceStringDigits(lines)))
	//p1
	//55186 too low
	//p2
	//54558 too low
	//54585 too high
}

func readInput() []string {
	f, _ := os.Open("input.txt")
	r := bufio.NewReader(f)
	var lines []string
	for {
		line, err := r.ReadString('\n')
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}
		lines = append(lines, strings.Trim(line, "\r"))
	}
	return lines
}

func sumCalibrationValuesFrom(lines []string) int {
	sum := 0
	for _, line := range lines {
		v := getCalibrationValueFrom(line)
		sum += v
	}
	return sum
}

func replaceStringDigits(lines []string) []string {
	res := make([]string, len(lines))
	r := strings.NewReplacer("twone", "21", "eightwo", "82", "oneight", "18", "one", "1", "two", "2", "three", "3", "four", "4", "five", "5", "six", "6", "seven", "7", "eight", "8", "nine", "9")
	for i, line := range lines {
		res[i] = r.Replace(line)
		fmt.Printf("%v is %v\n", line, res[i])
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
