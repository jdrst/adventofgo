package main

import (
	"testing"

	"github.com/jdrst/adventofgo/util"
)

func TestPartOne(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input string
		want  int
	}{
		{
			name:  "1",
			input: "roygbv",
			want:  11,
		},
		{
			name:  "2",
			input: "vbgyor",
			want:  30,
		},
		{
			name:  "3",
			input: "vvvvvv",
			want:  35,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := partOne(util.File(tt.input).WithOSLinebreaks())
			if got != tt.want {
				t.Errorf("partOne(%v) = %v, want %v", tt.input, got, tt.want)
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
			name:  "0",
			input: "rybryb",
			want:  32,
		},
		{
			name:  "1",
			input: "vrvbvg",
			want:  33,
		},
		{
			name:  "2",
			input: "groovyyoyo",
			want:  55,
		},
		{
			name:  "3",
			input: "roygbvroygbvroygbv",
			want:  103,
		},
		{
			name:  "4",
			input: "roygbv",
			want:  31,
		},
		{
			name:  "5",
			input: "rogbv",
			want:  25,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := partTwo(util.File(tt.input).WithOSLinebreaks())
			if got != tt.want {
				t.Errorf("partTwo(%v) = %v, want %v", tt.input, got, tt.want)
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
