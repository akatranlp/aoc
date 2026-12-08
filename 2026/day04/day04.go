package main

import (
	"aoc/lib/aoc"
	"aoc/lib/its"
	"fmt"
	"io"
	"regexp"
	"strings"
)

type Day04 struct{}

var _ aoc.Problem2 = (*Day04)(nil)

const chars = "roygbv"

func (*Day04) Part1(r io.Reader) int {
	count := 0
	for line := range its.Filter(its.ReaderToIter(r), its.FilterEmptyLines) {
		matcher := regexp.MustCompile(strings.ReplaceAll(line, "?", "."))
		for i := range len(line) {
			if i == 0 {
				continue
			}

		}
	}
	return 0
}

func (*Day04) Part2(r io.Reader) int {
	fmt.Println("Part2 not implemented")
	return -1
}

func (*Day04) Part3(r io.Reader) int {
	fmt.Println("Part3 not implemented")
	return -1
}
