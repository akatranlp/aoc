package main

import (
	"aoc/lib/aoc"
	"aoc/lib/its"
	"aoc/lib/utils"
	"io"
	"slices"
)

type Day01 struct{}

var _ aoc.Problem2 = (*Day01)(nil)

func (*Day01) Part1(r io.Reader) int {
	var res int
	for num := range its.Map(its.Filter(its.ReaderToIter(r), its.FilterEmptyLines), utils.MapStrToInt) {
		if num < 60 {
			res += 60 - num
		}
	}
	return res
}

func (*Day01) Part2(r io.Reader) int {
	var res int
	for num := range its.Map(its.Filter(its.ReaderToIter(r), its.FilterEmptyLines), utils.MapStrToInt) {
		if num < 60 {
			res += 60 - num
		} else if num > 60 {
			res += (num - 60) * 5
		}
	}
	return res
}

func (*Day01) Part3(r io.Reader) int {
	nums := slices.Collect(its.Map(its.Filter(its.ReaderToIter(r), its.FilterEmptyLines), utils.MapStrToInt))
	cups := nums[0 : len(nums)/2]
	temps := nums[len(nums)/2:]

	var res int
	for cupTemp, targetTemp := range its.Zip(slices.Values(cups), slices.Values(temps)) {
		if cupTemp < targetTemp {
			res += targetTemp - cupTemp
		} else if cupTemp > targetTemp {
			res += (cupTemp - targetTemp) * 5
		}
	}
	return res
}
