package main

import (
	"aoc/lib/aoc"
	"aoc/lib/its"
	"aoc/lib/utils"
	"io"
	"slices"
	"strings"
)

type Day02 struct{}

var _ aoc.Problem = (*Day02)(nil)

func MapInstruction(b byte) int {
	switch b {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		panic("error")
	}
}

func (d *Day02) Part1(r io.Reader) int {
	inss := slices.Collect(its.Map(slices.Values([]byte(strings.TrimSpace(string(utils.Must(io.ReadAll(r)))))), MapInstruction))
	return d.impl(inss)
}

func (*Day02) impl(inss []int) int {
	count := 0
	cur := 0
	for _, ins := range inss {
		steps := utils.Mod(ins-cur, 6)
		if steps == 0 {
			steps = 6
		}
		cur = ins
		count += steps
	}
	return count
}

func MapInstruction2(b byte) int {
	switch b {
	case 'r':
		return 6
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		panic("error")
	}
}

func (d *Day02) Part2(r io.Reader) int {
	s := slices.Sorted(its.Map(slices.Values([]byte(strings.TrimSpace(string(utils.Must(io.ReadAll(r)))))), MapInstruction2))
	slices.Reverse(s)
	inss := slices.Collect(its.Map(slices.Values(s), func(v int) int { return utils.Mod(v, 6) }))
	return d.impl(inss)
}
