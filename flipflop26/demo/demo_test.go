package main

import (
	"bytes"
	"testing"
)

var part1Test = `
11
22
30
34
48
8
57
57
69
69
69
`

func TestDay1(t *testing.T) {
	day1 := Demo{}
	t.Run("part 1", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := 474
		actual := day1.Part1(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %d actual %d\n", expected, actual)
		}
	})

	t.Run("part 2", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := 43
		actual := day1.Part2(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %d actual %d\n", expected, actual)
		}
	})

	t.Run("part 3", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := 690
		actual := day1.Part3(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %d actual %d\n", expected, actual)
		}
	})
}
