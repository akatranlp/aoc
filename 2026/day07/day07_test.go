package main

import (
	"bytes"
	"testing"
)

var part1Test = `
A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
`

func TestDay07(t *testing.T) {
	day07 := Day07{}
	t.Run("part 1", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := "10185,13797"
		actual := day07.Part1(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %s actual %s\n", expected, actual)
		}
	})

	t.Run("part 2", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := "-1"
		actual := day07.Part2(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %s actual %s\n", expected, actual)
		}
	})
}
