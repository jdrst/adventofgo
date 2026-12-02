package main

import (
	"fmt"
	"strings"

	"github.com/jdrst/adventofgo/util"
)

var (
	path = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
)

func main() {
	fmt.Printf("First part: %v\n", partOne(util.ReadFile("input.txt")))
	fmt.Printf("Second part: %v\n", partTwo(util.ReadFile("input.txt")))
}

func partOne(file util.File) int {
	dir := strings.Trim(string(file), "\r\n ")
	d := 0
	for _, c := range dir {
		for {
			d += 1
			if c == path[d%6] {
				break
			}
		}
	}
	return d
}

func partTwo(file util.File) int {
	dir := strings.Trim(string(file), "\r\n ")
	cnt := [6]int{}
	for _, c := range dir {
		switch c {
		case 'r':
			cnt[0] = cnt[0] + 1
		case 'v':
			cnt[1] = cnt[1] + 1
		case 'b':
			cnt[2] = cnt[2] + 1
		case 'g':
			cnt[3] = cnt[3] + 1
		case 'y':
			cnt[4] = cnt[4] + 1
		case 'o':
			cnt[5] = cnt[5] + 1
		}
	}

	cutoff := len(cnt)
	for i := len(cnt) - 1; i >= 0; i-- {
		if cnt[i] != 0 {
			break
		}
		cutoff -= 1
	}

	substeps := 0
	last := 0
	for _, n := range cnt[:cutoff] {
		if last > 0 {
			substeps += 1
		}
		if n == 0 {
			substeps += 1
		}
		last = n
	}

	sum := (cnt[0] + cnt[1] + cnt[2] + cnt[3] + cnt[4] + cnt[5]) * 6
	result := sum - substeps
	// fmt.Printf("dir: %v\ncounts: %v\nsum: %v\nsubsteps: %v\nresult: %v\n", dir, cnt, sum, substeps, result)

	return result
}
