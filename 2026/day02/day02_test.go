package main

import (
	"bytes"
	"fmt"
	"testing"
)

var part1Test = `
obbvb
`

func TestDay02(t *testing.T) {
	day02 := Day02{}
	t.Run("part 1", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := 16
		actual := day02.Part1(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %d actual %d\n", expected, actual)
		}
	})

	for i, test := range []struct {
		input    string
		expected int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	} {
		t.Run(fmt.Sprintf("part 2 - %d", i), func(t *testing.T) {
			input := bytes.NewBufferString(test.input)

			expected := test.expected
			actual := day02.Part2(input)

			if expected != actual {
				t.Fatalf("ERROR: expected %d actual %d\n", expected, actual)
			}
		})
	}
}
