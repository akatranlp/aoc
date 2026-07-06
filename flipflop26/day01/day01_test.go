package main

import (
	"bytes"
	"testing"
)

var part1Test = `
41
87
93
104
46
102
65
105
81
36
66
46
60
65
64
64
61
73
55
69
`

func TestDay01(t *testing.T) {
	day01 := Day01{}
	t.Run("part 1", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := 76
		actual := day01.Part1(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %d actual %d\n", expected, actual)
		}
	})

	t.Run("part 2", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := 1371
		actual := day01.Part2(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %d actual %d\n", expected, actual)
		}
	})

	t.Run("part 3", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := 1141
		actual := day01.Part3(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %d actual %d\n", expected, actual)
		}
	})
}
