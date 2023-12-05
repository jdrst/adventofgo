package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/jdrst/adventofgo/util"
)

func main() {
	fmt.Printf("First part: %v\n", partOne(util.ReadFile("input.txt")))
	fmt.Printf("Second part: %v\n", partTwo(util.ReadFile("input.txt")))
}

func partOne(file util.File) int {
	input := strings.Split(string(file), util.NewLine()+util.NewLine())
	seeds := parseSeedsFrom(input[0])
	mappingFuncs := make([]func(int) int, len(input[1:]))
	for i, set := range input[1:] {
		mappingFuncs[i] = parseMappingFuncFrom(set)
	}

	min := math.MaxInt

	for _, s := range seeds {
		for _, m := range mappingFuncs {
			s = m(s)
		}
		if s < min {
			min = s
		}
	}
	return min
}

func parseSeedsFrom(line string) []int {
	seeds := strings.Fields(strings.Split(line, ":")[1])
	res := make([]int, len(seeds))
	for i, s := range seeds {
		nr, err := strconv.Atoi(s)
		if err != nil {
			fmt.Println(err)
		}
		res[i] = nr
	}
	return res
}

type Range struct {
	min int
	max int
}

func parseSeedRangeFrom(line string) []Range {
	seeds := strings.Fields(strings.Split(line, ":")[1])
	res := make([]Range, 0)
	for i := 0; i < len(seeds)-1; i += 2 {
		min, err := strconv.Atoi(seeds[i])
		if err != nil {
			fmt.Println(err)
		}
		values, err := strconv.Atoi(seeds[i+1])
		if err != nil {
			fmt.Println(err)
		}
		res = append(res, Range{min, min + values - 1})
	}
	return res
}

type Mapping struct {
	destination int
	sourceMin   int
	sourceMax   int
}

func (m *Mapping) CheckAndApply(onNr int) (int, bool) {
	if onNr >= m.sourceMin && onNr <= m.sourceMax {
		return onNr - m.sourceMin + m.destination, true
	}
	return onNr, false
}

func NewMappingFrom(line string) Mapping {
	nrs := strings.Fields(line)
	dest, _ := strconv.Atoi(nrs[0])
	source, _ := strconv.Atoi(nrs[1])
	length, _ := strconv.Atoi(nrs[2])
	return Mapping{destination: dest, sourceMin: source, sourceMax: source + length}
}

func parseMappingFuncFrom(set string) func(int) int {
	lines := strings.Split(set, util.NewLine())
	mappings := make([]Mapping, len(lines))
	for i, line := range lines[1:] {
		mappings[i] = NewMappingFrom(line)
	}
	return func(numberToMap int) int {
		for _, m := range mappings {
			if n, ok := m.CheckAndApply(numberToMap); ok {
				return n
			}
		}
		return numberToMap
	}
}

func partTwo(file util.File) int {
	input := strings.Split(string(file), util.NewLine()+util.NewLine())
	seedRanges := parseSeedRangeFrom(input[0])
	mappingFuncs := make([]func(int) int, len(input[1:]))
	for i, set := range input[1:] {
		mappingFuncs[i] = parseMappingFuncFrom(set)
	}

	min := math.MaxInt
	for _, sr := range seedRanges {
		for i := sr.min; i <= sr.max; i++ {
			s := i
			for _, m := range mappingFuncs {
				s = m(s)
			}
			if s < min {
				min = s
			}
		}
	}
	return min
}
