package main

import (
	"aoc/lib/its"
	"aoc/lib/utils"
	"io"
	"slices"
	"strings"
)

type Day08 struct{}

func (*Day08) Part1(r io.Reader) string {
	data := slices.Collect(its.Filter(its.ReaderToIter(r), its.FilterEmptyLines))
	seed := strings.SplitN(data[0], " ", 2)[1]
	pWstart := utils.MapStrToInt(strings.SplitN(data[1], " ", 3)[2])
	pWLen := utils.MapStrToInt(strings.SplitN(data[2], " ", 3)[2])
	strLen := pWstart + pWLen

	s := seed
	for i := 1; len(s) < strLen; i++ {
		appendix := []byte(s[i-1 : i-1+i])
		slices.Reverse(appendix)
		s += string(appendix)
	}

	return s[pWstart-1 : pWstart-1+pWLen]
}

func (*Day08) Part2(r io.Reader) string {
	data := slices.Collect(its.Filter(its.ReaderToIter(r), its.FilterEmptyLines))
	seed := strings.SplitN(data[0], " ", 2)[1]
	pWstart := utils.MapStrToInt(strings.SplitN(data[1], " ", 3)[2])

	pWstart += 100000000000000
	pWLen := utils.MapStrToInt(strings.SplitN(data[2], " ", 3)[2])
	strLen := pWstart + pWLen

	s := seed
	for i := 1; len(s) < strLen; i++ {
		appendix := []byte(s[i-1 : i-1+i])
		slices.Reverse(appendix)
		s += string(appendix)
	}

	return s[pWstart-1 : pWstart-1+pWLen]
}
