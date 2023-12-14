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
	lines := file.AsLines()

	sum := 0
	for _, l := range lines {
		r := recordFrom(l)
		sum += possibilitiesFor(r, 0, strings.Count(r.conditions, "?"), strings.Count(r.conditions, "#"), sumOf(r.sizes), make(map[string]int, 0))
	}

	return sum
}

func partTwo(file util.File) int {
	lines := file.AsLines()

	sum := 0
	for _, l := range lines {
		r := recordFrom(foldRecord(l))
		sum += possibilitiesFor(r, 0, strings.Count(r.conditions, "?"), strings.Count(r.conditions, "#"), sumOf(r.sizes), make(map[string]int, 0))
	}

	return sum
}

func possibilitiesFor(r Record, broken, qs, bs, sumOfSizes int, memo map[string]int) int {
	//are we done?
	if len(r.sizes) == 0 || len(r.sizes) == 1 && broken > 0 && r.sizes[0] == broken {
		if bs == 0 {
			return 1
		}
		return 0
	}

	//can't possibly fit
	if bs+qs+broken < sumOfSizes {
		return 0
	}

	//can't possibly fit
	if len(r.conditions) == 0 {
		return 0
	}

	recStr := r.StringWithBroken(broken)
	if res, ok := memo[recStr]; ok {
		return res
	}

	//check next character
	size := r.sizes[0]
	current := r.conditions[0]

	switch current {
	case '?':
		//we have found a part that can be both
		r.conditions = string(append([]byte{'.'}, []byte(r.conditions[1:])...))
		dot := possibilitiesFor(r, broken, qs-1, bs, sumOfSizes, memo)
		r.conditions = string(append([]byte{'#'}, []byte(r.conditions[1:])...))
		hash := possibilitiesFor(r, broken, qs-1, bs+1, sumOfSizes, memo)
		memo[recStr] = dot + hash
		return dot + hash
	case '#':
		//we have found a broken part
		r.conditions = r.conditions[1:]

		res := possibilitiesFor(r, broken+1, qs, bs-1, sumOfSizes, memo)
		memo[recStr] = res
		return res
	case '.':
		//we must have reached the end of the current size or we haven't matched a broken part yet
		if broken == size || broken == 0 {
			r.conditions = r.conditions[1:]
			if broken == size {
				r.sizes = r.sizes[1:]
				sumOfSizes -= size
			}
			res := possibilitiesFor(r, 0, qs, bs, sumOfSizes, memo)
			memo[recStr] = res
			return res
		}
		return 0
	default:
		panic("unknown character")
	}
}

type Record struct {
	conditions string
	sizes      []int
}

func recordFrom(line util.Line) Record {
	s := strings.Split(string(line), " ")
	strSizes := strings.Split(s[1], ",")
	sizes := make([]int, len(strSizes))
	for i, size := range strSizes {
		sizes[i] = util.ToInt(size)
	}
	return Record{
		conditions: s[0],
		sizes:      sizes,
	}
}

func (r Record) StringWithBroken(broken int) string {
	sb := strings.Builder{}
	sb.WriteString(r.conditions)
	sb.WriteByte(' ')
	sb.WriteString(fmt.Sprintf("%v", r.sizes[0]))
	for i := 1; i < len(r.sizes); i++ {
		sb.WriteByte(',')
		sb.WriteString(fmt.Sprintf("%v", r.sizes[i]))
	}
	sb.WriteByte(' ')
	sb.WriteString(fmt.Sprintf("%v", broken))
	return sb.String()
}

func sumOf(sizes []int) int {
	sum := 0
	for _, s := range sizes {
		sum += s
	}
	return sum
}

func foldRecord(line util.Line) util.Line {
	s := strings.Split(string(line), " ")
	sb := strings.Builder{}
	for i := 0; i < 5; i++ {
		sb.WriteString(s[0])
		if i < 4 {
			sb.WriteRune('?')
		}
	}
	sb.WriteRune(' ')
	for i := 0; i < 5; i++ {
		sb.WriteString(s[1])
		if i < 4 {
			sb.WriteRune(',')
		}
	}
	return util.Line(sb.String())
}
