package main

import (
	"aoc/lib/its"
	"aoc/lib/map2d"
	aocSlices "aoc/lib/slices"
	"aoc/lib/utils"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

type Day06 struct{}

func (*Day06) Part1(r io.Reader) string {

	graph := make(map[string][]string)

	for line := range its.Filter(its.ReaderToIter(r), its.FilterEmptyLines) {
		parts := strings.SplitN(line, "-", 2)
		id := parts[0]
		connections := strings.Split(parts[1], ",")
		graph[id] = append(graph[id], connections...)
		for _, conn := range connections {
			graph[conn] = append(graph[conn], id)
		}
	}

	edges := aocSlices.NewSet[string]()
	corners := aocSlices.NewSet[string]()

	for id, conn := range graph {
		if len(conn) == 2 {
			corners.Set(id)
		} else if len(conn) == 3 {
			edges.Set(id)
		}
	}

	if len(corners) != 4 {
		panic("what ?!")
	}

	seen := edges.SetIter(maps.Keys(corners))
	step := slices.Collect(maps.Keys(seen))

	for len(step) > 1 {
		var newStep []string
		for _, id := range step {
			for _, conn := range graph[id] {
				if !seen.Has(conn) {
					seen.Set(conn)
					newStep = append(newStep, conn)
				}
			}
		}
		step = newStep
	}

	return step[0]
}

func stringToVec(s string) map2d.Vector2 {
	parts := strings.SplitN(s, ",", 2)
	return map2d.NewVector2(
		utils.MapStrToInt(parts[0]),
		utils.MapStrToInt(parts[1]),
	)
}

func (*Day06) Part2(r io.Reader, searchId, coord1, coord2, coord3 string) string {
	id1 := stringToVec(coord1)
	id2 := stringToVec(coord2)
	id3 := stringToVec(coord3)

	graph := make(map[string]aocSlices.Set[string])

	for line := range its.Filter(its.ReaderToIter(r), its.FilterEmptyLines) {
		parts := strings.SplitN(line, "-", 2)
		id := parts[0]
		connections := strings.Split(parts[1], ",")
		set, ok := graph[id]
		if !ok {
			set = aocSlices.NewSet[string]()
			graph[id] = set
		}
		set.SetValues(connections...)
		for _, conn := range connections {
			set, ok := graph[conn]
			if !ok {
				set = aocSlices.NewSet[string]()
				graph[conn] = set
			}
			set.Set(id)
		}
	}

	depth := 1
	seen := aocSlices.NewSetWithValues(searchId)
	queue := []string{searchId}
	distance1, distance2, distance3 := -1, -1, -1

	for distance1 < 0 || distance2 < 0 || distance3 < 0 {
		var newQueue []string

		for _, id := range queue {
			neighbours := graph[id]
			if neighbours.Has("1") && distance1 < 0 {
				distance1 = depth
			}
			if neighbours.Has("2") && distance2 < 0 {
				distance2 = depth
			}
			if neighbours.Has("3") && distance3 < 0 {
				distance3 = depth
			}
			for n := range neighbours {
				if !seen.Has(n) {
					newQueue = append(newQueue, n)
					seen.Set(n)
				}
			}
		}

		queue = newQueue
		depth++
	}

	fmt.Println(id1, id2, id3)
	fmt.Println(distance1, distance2, distance3)

	return "-1"
}
