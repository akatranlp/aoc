package main

import (
	"bytes"
	"testing"
)

var part1Test = `
[9] [*9] [/2] [1->9] [oct] [bksp]
`

func TestDay05(t *testing.T) {
	day05 := Day05{}
	t.Run("part 1", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := 4268
		actual := day05.Part1(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %d actual %d\n", expected, actual)
		}
	})

	t.Run("part 2", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := 35332647
		actual := day05.Part2(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %d actual %d\n", expected, actual)
		}
	})
}
