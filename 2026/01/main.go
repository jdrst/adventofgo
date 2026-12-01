package main

import (
	"fmt"
	"sort"

	"github.com/jdrst/adventofgo/util"
)

func main() {
	fmt.Printf("First part: %v\n", partOne(util.ReadFile("input.txt")))
	fmt.Printf("Second part: %v\n", partTwo(util.ReadFile("input.txt")))
}

func partOne(file util.File) int {
	ts := countAndSort(file)
	return ts[0] * ts[1] * ts[2]
}

func partTwo(file util.File) int {
	ts := countAndSort(file)
	l := len(ts)
	return ts[l-1] * ts[l-2] * ts[l-3]
}

func countAndSort(file util.File) []int {
	lines := file.AsLines()
	ints := make(map[int]int)
	for _, l := range lines {
		i := l.AsInt()
		if c, ok := ints[i]; ok {
			ints[i] = c + 1
		} else {
			ints[i] = 1
		}
	}

	ts := make([]int, 0)
	for k := range ints {
		ts = append(ts, k)
	}

	sort.SliceStable(ts, func(i, j int) bool {
		return ints[ts[i]] > ints[ts[j]]
	})

	return ts
}
