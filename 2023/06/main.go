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
	lines := strings.Split(string(file), util.NewLine())
	res := 1
	times := strings.Fields(lines[0])[1:]
	distances := strings.Fields(lines[1])[1:]
	for i, ts := range times {
		t, err := strconv.Atoi(ts)
		if err != nil {
			fmt.Println(err)
		}
		d, err := strconv.Atoi(distances[i])
		if err != nil {
			fmt.Println(err)
		}
		res *= winningOptions(t, d)
	}
	return res
}

func winningOptions(time, distance int) int {
	res := 0
	for i := 1; i <= time; i++ {
		speed := i
		runTime := time - speed
		runDistance := speed * runTime
		if runDistance > distance {
			res++
		}
	}
	return res
}

func partTwo(file util.File) int {
	lines := strings.Split(string(file), util.NewLine())
	times := strings.Fields(lines[0])[1:]
	distances := strings.Fields(lines[1])[1:]

	t, err := strconv.Atoi(strings.Join(times, ""))
	if err != nil {
		fmt.Println(err)
	}
	d, err := strconv.Atoi(strings.Join(distances, ""))
	if err != nil {
		fmt.Println(err)
	}

	return winningOptions(t, d)
}
