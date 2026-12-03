package main

import (
	"aoc/lib/aoc"
	"aoc/lib/map2d"
	"fmt"
	"io"
)

type Day03 struct{}

var _ aoc.Problem2 = (*Day03)(nil)

func (*Day03) Part1(r io.Reader) int {
	field := map2d.NewCellMap(r, map2d.CellMapFn)
	count := 0
	for y := range field.Cols {
		for x := range field.Rows {
			maxDistance := min(field.Cols-y, field.Rows-x)
			if maxDistance == 0 {
				continue
			}
			topLeft := field.Get(map2d.NewVector2(x, y))
			if topLeft.Value != '#' {
				continue
			}
			for z := range maxDistance - 1 {
				newX := x + z + 1
				newY := y + z + 1
				topRight := field.Get(map2d.NewVector2(newX, y))
				bottomLeft := field.Get(map2d.NewVector2(x, newY))
				bottomRight := field.Get(map2d.NewVector2(newX, newY))
				if topRight.Value == '#' &&
					bottomLeft.Value == '#' &&
					bottomRight.Value == '#' {
					count++
				}
			}
		}
	}
	return count
}

func (*Day03) Part2(r io.Reader) int {
	field := map2d.NewCellMap(r, map2d.CellMapFn)
	count := 0
	for y := range field.Cols {
		for x := range field.Rows {
			maxDistance := min(field.Cols-y, field.Rows-x)
			if maxDistance == 0 {
				continue
			}
			topLeft := field.Get(map2d.NewVector2(x, y))
			if topLeft.Value != '#' {
				continue
			}
			maxDownDistance := x
			for w := range maxDownDistance + 1 {
				newX := x - w
				for z := range maxDistance - 1 {
					topRight := field.Get(map2d.NewVector2(newX+z+1, y+w))
					bottomLeft := field.Get(map2d.NewVector2(newX, y+z-w+1))
					bottomRight := field.Get(map2d.NewVector2(newX+z-w+1, y+z+1))
					if topRight.Value == '#' &&
						bottomLeft.Value == '#' &&
						bottomRight.Value == '#' {
						count++
					}
				}
			}
		}
	}
	return count
}

func (*Day03) Part3(r io.Reader) int {
	fmt.Println("Part3 not implemented")
	return -1
}
