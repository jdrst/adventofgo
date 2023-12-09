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
		_, n := nextValuesFor(string(l))
		sum += n
	}
	return sum
}

func partTwo(file util.File) int {
	lines := file.AsLines()

	sum := 0
	for _, l := range lines {
		n, _ := nextValuesFor(string(l))
		sum += n
	}
	return sum
}

func nextValuesFor(line string) (int, int) {
	fields := strings.Fields(line)
	ints := make([]int, len(fields))
	for i, ns := range fields {
		n, err := strconv.Atoi(ns)
		if err != nil {
			panic(fmt.Sprintf("couldn't convert '%v' to int: %v", ns, err))
		}
		ints[i] = n
	}

	diffs := make([][]int, 0)
	diffs = append(diffs, ints)
	i := 0
	for {
		diff := make([]int, 0)
		current := diffs[i][0]
		for _, n := range diffs[i][1:] {
			diff, current = append(diff, n-current), n
		}
		diffs = append(diffs, diff)
		i++
		if isAllZero(diff) {
			break
		}
	}

	before, next := 0, 0
	for i := len(diffs) - 1; i >= 0; i-- {
		current := diffs[i]
		next = next + current[len(current)-1]
		before = current[0] - before
	}

	return before, next
}

func isAllZero(ints []int) bool {
	for _, n := range ints {
		if n != 0 {
			return false
		}
	}
	return true
}
