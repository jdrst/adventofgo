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

func partOne(file util.File) int {
	input := strings.Split(string(file), util.NewLine()+util.NewLine())

	patterns := make([][]string, len(input))
	for i, p := range input {
		patterns[i] = strings.Split(p, util.NewLine())
	}

	res := 0
	for _, p := range patterns {
		var l int
		var ok bool
		if l, ok = findReflection(rotate(p)); ok {
			res += l
		} else {
			l, _ = findReflection(p)
			res += l * 100
		}
	}

	return res
}

func partTwo(file util.File) int {
	input := strings.Split(string(file), util.NewLine()+util.NewLine())

	patterns := make([][]string, len(input))
	for i, p := range input {
		patterns[i] = strings.Split(p, util.NewLine())
	}

	res := 0
	for _, p := range patterns {
		var l int
		var ok bool
		if l, ok = findReflectionWithSmudge(rotate(p)); ok {
			res += l
		} else {
			l, _ = findReflectionWithSmudge(p)
			res += l * 100
		}
	}

	return res
}

func rotate(pattern []string) []string {
	res := make([]string, 0)
	sb := strings.Builder{}
	for i := 0; i < len(pattern[0]); i++ {
		for j := 0; j < len(pattern); j++ {
			sb.WriteByte(pattern[j][i])
		}
		res = append(res, reverse(sb.String()))
		sb.Reset()
	}
	return res
}

func reverse(s string) string {
	sb := strings.Builder{}
	for i := len(s) - 1; i >= 0; i-- {
		sb.WriteByte(s[i])
	}
	return sb.String()
}

func print(pattern []string) {
	for i, p := range pattern {
		fmt.Printf("%d %s\n", i+1, p)
	}
}

func difference(a, b string) int {
	res := 0
	for i, c := range a {
		if byte(c) != b[i] {
			res++
		}
	}
	// fmt.Printf("diff between '%s' and '%s' is %d\n", a, b, res)
	return res
}

func findReflection(pattern []string) (int, bool) {
	for i := 1; i < len(pattern); i++ {
		if pattern[i] == pattern[i-1] {
			if isReflectionLine(i, pattern) {
				return i, true
			}
		}
	}
	return 0, false
}

func isReflectionLine(line int, pattern []string) bool {
	toCheck := min(len(pattern)-line, line)
	for i := 1; i < toCheck; i++ {
		if pattern[line+i] != pattern[line-1-i] {
			return false
		}
	}
	return true
}

func findReflectionWithSmudge(pattern []string) (int, bool) {
	for i := 1; i < len(pattern); i++ {
		hasFix := difference(pattern[i], pattern[i-1]) == 1
		if pattern[i] == pattern[i-1] || hasFix {
			if isReflectionLineWithSmudge(i, pattern, hasFix) {
				return i, true
			}
		}
	}
	return 0, false
}

func isReflectionLineWithSmudge(line int, pattern []string, hasFix bool) bool {
	toCheck := min(len(pattern)-line, line)
	for i := 1; i < toCheck; i++ {
		if hasFix && pattern[line+i] != pattern[line-1-i] {
			return false
		}
		//wtf, i don't understand my own solution..
		//we should be able to cancel here if the diff is not 1 or 0 but if we do the result is wrong
		if !hasFix {
			hasFix = difference(pattern[line+i], pattern[line-1-i]) == 1
		}
	}
	return hasFix
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
