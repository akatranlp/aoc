package main

import (
	"aoc/lib/its"
	"aoc/lib/map2d"
	"aoc/lib/utils"
	"fmt"
	"io"
	"regexp"
)

type Day07 struct{}

var point = "([A-Z]+)"
var coord = "([-+]?[0-9]+)"

var exactMatcher = regexp.MustCompile(fmt.Sprintf(`%s is at %s,%s`, point, coord, coord))
var difMatcher = regexp.MustCompile(fmt.Sprintf(`%s is %s,%s from %s`, point, coord, coord, point))
var betweenMatcher = regexp.MustCompile(fmt.Sprintf(`%s is between %s and %s`, point, point, point))

type Location interface {
	Eval(res map[string]Location) map2d.Vector2
}

type LocationVec struct {
	Loc map2d.Vector2
}

func (l LocationVec) Eval(res map[string]Location) map2d.Vector2 {
	return l.Loc
}

type LocationBetween struct {
	Left, Right string
}

func (l LocationBetween) Eval(res map[string]Location) map2d.Vector2 {
	left, right := res[l.Left], res[l.Right]
	rRight, ok := right.(LocationVec)
	if !ok {
		loc := right.Eval(res)
		rRight = LocationVec{loc}
		res[l.Right] = rRight
	}
	rLeft, ok := left.(LocationVec)
	if !ok {
		loc := left.Eval(res)
		rLeft = LocationVec{loc}
		res[l.Left] = rLeft
	}
	return rRight.Loc.Between(rLeft.Loc)
}

type LocationDif struct {
	Ref string
	Dif map2d.Vector2
}

func (l LocationDif) Eval(res map[string]Location) map2d.Vector2 {
	ref := res[l.Ref]
	r, ok := ref.(LocationVec)
	if !ok {
		loc := ref.Eval(res)
		r = LocationVec{loc}
		res[l.Ref] = r
	}
	return r.Loc.Add(l.Dif)
}

func (*Day07) Part1(r io.Reader) string {
	mapping := make(map[string]Location)
	for line := range its.Filter(its.ReaderToIter(r), its.FilterEmptyLines) {
		if exactMatcher.MatchString(line) {
			parts := exactMatcher.FindStringSubmatch(line)
			point := parts[1]
			x := utils.MapStrToInt(parts[2])
			y := utils.MapStrToInt(parts[3])
			mapping[point] = LocationVec{map2d.NewVector2(x, y)}
		} else if difMatcher.MatchString(line) {
			parts := difMatcher.FindStringSubmatch(line)
			point := parts[1]
			x := utils.MapStrToInt(parts[2])
			y := utils.MapStrToInt(parts[3])
			ref := parts[4]
			mapping[point] = LocationDif{ref, map2d.NewVector2(x, y)}
		} else if betweenMatcher.MatchString(line) {
			parts := betweenMatcher.FindStringSubmatch(line)
			point := parts[1]
			left := parts[2]
			right := parts[3]
			mapping[point] = LocationBetween{left, right}
		}
	}
	for point, loc := range mapping {
		fmt.Printf("%s => %T\n", point, loc)
	}
	res := mapping["SHOVEL"].Eval(mapping)
	return fmt.Sprintf("%d,%d", res.X, res.Y)
}

func (*Day07) Part2(r io.Reader) string {
	fmt.Println("Part2 not implemented")
	return "-1"
}
