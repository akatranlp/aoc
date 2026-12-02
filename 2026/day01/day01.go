package main

import (
	"aoc/lib/aoc"
	"aoc/lib/its"
	"aoc/lib/utils"
	"io"
	"maps"
	"slices"
)

type Day01 struct{}

var _ aoc.Problem = (*Day01)(nil)

type Entry struct {
	key   int
	value int
}

func (*Day01) Part1(r io.Reader) int {
	res := make(map[int]int)
	for row := range its.Map(its.Filter(its.ReaderToIter(r), its.FilterEmptyLines), utils.MapStrToInt) {
		res[row] += 1
	}
	sortedEntries := slices.SortedFunc(
		its.Map2(maps.All(res), func(k int, v int) Entry {
			return Entry{k, v}
		}), func(a, b Entry) int { return a.value - b.value })
	n := len(sortedEntries)
	return sortedEntries[n-1].key * sortedEntries[n-2].key * sortedEntries[n-3].key
}

func (*Day01) Part2(r io.Reader) int {
	res := make(map[int]int)
	for row := range its.Map(its.Filter(its.ReaderToIter(r), its.FilterEmptyLines), utils.MapStrToInt) {
		res[row] += 1
	}
	sortedEntries := slices.SortedFunc(
		its.Map2(maps.All(res), func(k int, v int) Entry {
			return Entry{k, v}
		}), func(a, b Entry) int { return a.value - b.value })
	return sortedEntries[0].key * sortedEntries[1].key * sortedEntries[2].key
}
