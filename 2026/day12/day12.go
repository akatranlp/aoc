package main

import (
	"aoc/lib/aoc"
	"aoc/lib/its"
	"fmt"
	"io"
	"regexp"
	"strings"
)

type Day12 struct{}

var _ aoc.Problem2 = (*Day12)(nil)

type Room struct {
	Name          string
	RecursiveMode string
	MundaneMode   string
}

var roomMatcher = regexp.MustCompile(`Room "(.)":`)

func (*Day12) Part1(r io.Reader) int {
	var rooms []Room
	for room := range its.ReaderToIter(r, its.SplitByString("\n\n\n")) {
		roomStr := strings.Split(room, "\n\n")
		matches := roomMatcher.FindStringSubmatch(roomStr[0])
		rooms = append(rooms, Room{matches[1], strings.TrimSpace(roomStr[1]), strings.TrimSpace(roomStr[2])})
	}
	fmt.Println(rooms)
	return -1
}

func (*Day12) Part2(r io.Reader) int {
	fmt.Println("Part2 not implemented")
	return -1
}

func (*Day12) Part3(r io.Reader) int {
	fmt.Println("Part3 not implemented")
	return -1
}
