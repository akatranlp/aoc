package main

import (
	"bytes"
	"testing"
)

var part1Test = `
Seed: abcde
Password start: 60
Password length: 8
`

func TestDay08(t *testing.T) {
	day08 := Day08{}
	t.Run("part 1", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := "dceacbed"
		actual := day08.Part1(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %s actual %s\n", expected, actual)
		}
	})

	t.Run("part 2", func(t *testing.T) {
		input := bytes.NewBufferString(part1Test)

		expected := "edebcaac"
		actual := day08.Part2(input)

		if expected != actual {
			t.Fatalf("ERROR: expected %s actual %s\n", expected, actual)
		}
	})
}
