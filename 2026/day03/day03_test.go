package main

import (
	"aoc/lib/utils"
	"bytes"
	"fmt"
	"testing"
)

type Test struct {
	input    string
	expected int
}

var part1Tests = []Test{
	{utils.TrimLines(
		`#...#
		 .....
		 .....
		 .....
		 #...#`,
	), 1},
	{utils.TrimLines(
		`.#..#
		 .....
		 .....
		 .#..#
		 .....`,
	), 1},
	{utils.TrimLines(
		`.....
		 .....
		 .##..
		 .##..
		 .....`,
	), 1},
	{utils.TrimLines(
		`#.###
		 .##.#
		 ##.##
		 .#.#.
		 .##.#`,
	), 1},
	{utils.TrimLines(
		`#..#
		 .##.
		 .##.
		 #..#`,
	), 2},
	{utils.TrimLines(
		`#...#
		 .....
		 ..#.#
		 .....
		 #.#.#`,
	), 2},
	{utils.TrimLines(
		`#...#..
		 .......
		 ..#...#
		 .......
		 #...#..
		 .......
		 ..#...#`,
	), 2},
	{utils.TrimLines(
		`.##..
		 .##.#
		 .....
		 #.##.
		 ..##.`,
	), 2},
	{utils.TrimLines(
		`#.#.#
		 .....
		 #.#.#
		 .....
		 #.#.#`,
	), 5},
	{utils.TrimLines(
		`#####
		 #####
		 #####
		 #####
		 #####`,
	), 30},
}

var part2Tests = []Test{
	{utils.TrimLines(
		`#...#
		 .....
		 .....
		 .....
		 #...#`,
	), 1},
	{utils.TrimLines(
		`.#...
		 ....#
		 .....
		 #....
		 ...#.`,
	), 1},
	{utils.TrimLines(
		`..#..
		 .....
		 #...#
		 .....
		 ..#..`,
	), 1},
	{utils.TrimLines(
		`...#.
		 #....
		 .....
		 ....#
		 .#...`,
	), 1},
	{utils.TrimLines(
		`....#..
		 .......
		 #......
		 .......
		 ......#
		 .......
		 ..#....`,
	), 1},
	{utils.TrimLines(
		`#..#..#
		 .......
		 .......
		 #..#..#
		 .......
		 .......
		 #..#..#`,
	), 6},
	{utils.TrimLines(
		`..#....
		 ....#..
		 .#....#
		 ...#...
		 #....#.
		 ..#....
		 ....#..`,
	), 6},
	{utils.TrimLines(
		`#.###
		 .##.#
		 ##.##
		 .#.#.
		 .##.#`,
	), 5},
	{utils.TrimLines(
		`#######
		 #######
		 #######
		 #######
		 #######
		 #######
		 #######`,
	), 196},
}

func TestDay03(t *testing.T) {
	day03 := Day03{}

	for i, test := range part1Tests {
		t.Run(fmt.Sprintf("part 1 - %d", i), func(t *testing.T) {

			input := bytes.NewBufferString(test.input)

			expected := test.expected
			actual := day03.Part1(input)

			if expected != actual {
				t.Fatalf("ERROR: expected %d actual %d\n", expected, actual)
			}
		})
	}

	for i, test := range part2Tests {
		t.Run(fmt.Sprintf("part 2 - %d", i), func(t *testing.T) {
			input := bytes.NewBufferString(test.input)

			expected := test.expected
			actual := day03.Part2(input)

			if expected != actual {
				t.Fatalf("ERROR: expected %d actual %d\n", expected, actual)
			}
		})
	}
}
