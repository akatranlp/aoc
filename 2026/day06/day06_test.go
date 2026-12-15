package main

import (
	"bytes"
	"testing"
)

var part1Test = `
7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

func TestDay06(t *testing.T) {
	day06 := Day06{}
	t.Run("part 1", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := "6"
		actual := day06.Part1(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %s actual %s\n", expected, actual)
		}
	})

	t.Run("part 2", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := "12,22"
		actual := day06.Part2(input, "7", "11,20", "10,22", "12,20")

		if expected != actual {
			t.Fatalf("ERROR: expected %s actual %s\n", expected, actual)
		}
	})
}
