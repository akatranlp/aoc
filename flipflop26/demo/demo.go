package main

import (
	"aoc/lib/aoc"
	"aoc/lib/its"
	"aoc/lib/utils"
	"io"
	"math"
)

type Demo struct{}

var _ aoc.Problem2 = (*Demo)(nil)

func (*Demo) Part1(r io.Reader) int {
	return its.Reduce(its.Map(its.Filter(its.ReaderToIter(r), its.FilterEmptyLines), utils.MapStrToInt), 0, func(acc int, row int) int { return acc + row })
}

func (*Demo) Part2(r io.Reader) int {
	type Avg struct {
		total int
		size  int
	}

	avg := its.Reduce(its.Map(its.Filter(its.ReaderToIter(r), its.FilterEmptyLines), utils.MapStrToInt), Avg{}, func(acc Avg, row int) Avg { return Avg{total: acc.total + row, size: acc.size + 1} })
	return int(math.Round(float64(avg.total) / float64(avg.size)))
}

func (*Demo) Part3(r io.Reader) int {
	numbersFreq := make(map[int]int)
	digitsFreq := make(map[int]int)

	for row := range its.Filter(its.ReaderToIter(r), its.FilterEmptyLines) {
		number := utils.MapStrToInt(row)
		numbersFreq[number]++

		for _, d := range row {
			digit := int(d - '0')
			digitsFreq[digit]++
		}
	}

	maxNum, maxCount := -1, math.MinInt
	for num, count := range numbersFreq {
		if count > maxCount {
			maxNum, maxCount = num, count
		}
	}

	minDigit, minCount := -1, math.MaxInt
	for digit, count := range digitsFreq {
		if count < minCount {
			minDigit, minCount = digit, count
		}
	}
	return maxNum*10 + minDigit
}
