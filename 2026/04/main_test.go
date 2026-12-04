package main

import (
	"testing"

	"github.com/jdrst/adventofgo/util"
)

var testInputOne = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
`

var testInputTwo = `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r
`

func TestPartOne(t *testing.T) {
	expected := 16
	actual := partOne(util.File(testInputOne).WithOSLinebreaks())
	if actual != expected {
		t.Errorf("expected was: %v \n actual is: %v", expected, actual)
	}
}

func TestPartTwo(t *testing.T) {
	expected := 16
	actual := partTwo(util.File(testInputTwo).WithOSLinebreaks())
	if actual != expected {
		t.Errorf("\nexpected was: %v\nactual is: %v", expected, actual)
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

func Test_findMin(t *testing.T) {
	tests := []struct {
		name    string
		barcode string
		want    int
	}{
		// TODO: Add test cases.
		{
			name:    "1",
			barcode: "rgbrgbrgbr",
			want:    3,
		},
		{
			name:    "1",
			barcode: "?rv",
			want:    2,
		},
		{
			name:    "1",
			barcode: "o??v???y",
			want:    5,
		},
		{
			name:    "1",
			barcode: "??bg?v??",
			want:    4,
		},
		{
			name:    "1",
			barcode: "??b?????",
			want:    1,
		},
		{
			name:    "1",
			barcode: "???",
			want:    1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findMin(tt.barcode)
			if got != tt.want {
				t.Errorf("findMin(%v) = %v, want %v", tt.barcode, got, tt.want)
			}
		})
	}
}
