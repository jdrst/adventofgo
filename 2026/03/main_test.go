package main

import (
	"testing"

	"github.com/jdrst/adventofgo/util"
)

var testInput = `#####
#####
#####
#####
#####`

func TestPartOne(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input string
		want  int
	}{
		{
			name: "1",
			input: `#...#
.....
.....
.....
#...#`,
			want: 1,
		},
		{
			name: "2",
			input: `.#..#
.....
.....
.#..#
.....`,
			want: 1,
		},
		{
			name: "3",
			input: `.....
.....
.##..
.##..
.....`,
			want: 1,
		},
		{
			name: "4",
			input: `#.###
.##.#
##.##
.#.#.
.##.#`,
			want: 1,
		},
		{
			name: "5",
			input: `#..#
.##.
.##.
#..#`,
			want: 2,
		},
		{
			name: "6",
			input: `#...#
.....
..#.#
.....
#.#.#`,
			want: 2,
		},
		{
			name: "7",
			input: `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`,
			want: 2,
		},
		{
			name: "8",
			input: `.##..
.##.#
.....
#.##.
..##.`,
			want: 2,
		},
		{
			name: "9",
			input: `#.#.#
.....
#.#.#
.....
#.#.#`,
			want: 5,
		},
		{
			name: "10",
			input: `#####
#####
#####
#####
#####`,
			want: 30,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := partOne(util.File(tt.input).WithOSLinebreaks())
			if tt.want != got {
				t.Errorf("partOne(%v) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

func TestPartTwo(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input string
		want  int
	}{
		{
			name: "1",
			input: `#...#
.....
.....
.....
#...#
`,
			want: 1,
		},
		{
			name: "2",
			input: `.#...
....#
.....
#....
...#.
`,
			want: 1,
		},
		{
			name: "3",
			input: `..#..
.....
#...#
.....
..#..
`,
			want: 1,
		},
		{
			name: "4",
			input: `....#..
.......
#......
.......
......#
.......
..#....
`,
			want: 1,
		},
		{
			name: "5",
			input: `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
`,
			want: 6,
		},
		{
			name: "6",
			input: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
`,
			want: 6,
		},
		{
			name: "7",
			input: `#.###
.##.#
##.##
.#.#.
.##.#
`,
			want: 5,
		},
		{
			name: "8",
			input: `#######
#######
#######
#######
#######
#######
#######
`,
			want: 196,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := partTwo(util.File(tt.input).WithOSLinebreaks())
			if tt.want != got {
				t.Errorf("partTwo(%v) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

func BenchmarkPartOne(b *testing.B) {
	input := util.ReadFile("input.txt")
	for b.Loop() {
		partOne(input)
	}
}

func BenchmarkPartTwo(b *testing.B) {
	input := util.ReadFile("input.txt")
	for b.Loop() {
		partTwo(input)
	}
}
