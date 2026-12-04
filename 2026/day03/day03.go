package main

import (
	"aoc/lib/aoc"
	"aoc/lib/map2d"
	"io"
)

type Day03 struct{}

var _ aoc.Problem = (*Day03)(nil)

func (*Day03) Part1(r io.Reader) int {
	field := map2d.NewCellMap(r, map2d.CellMapFn)
	count := 0
	for y := range field.Rows {
		for x := range field.Cols {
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
	for y := range field.Rows {
		for x := range field.Cols {
			topLeft := map2d.NewVector2(x, y)
			tlv := field.Get(topLeft)
			if tlv.Value != '#' {
				continue
			}

			for z := range field.Cols {
				topLeftC := topLeft
				topRightC := map2d.NewVector2(x+z+1, y)
				bottomLeftC := map2d.NewVector2(x, y+z+1)
				bottomRightC := map2d.NewVector2(x+z+1, y+z+1)

				for r := range x + 1 {
					cornerDif := map2d.NewVector2(-r, 0)
					newTopLeftC := topLeftC.Add(cornerDif)
					newTopRightC := topRightC.Add(cornerDif)
					newBottomLeftC := bottomLeftC.Add(cornerDif)
					newBottomRightC := bottomRightC.Add(cornerDif)

					topRight := newTopRightC.Add(map2d.NewVector2(0, r))
					bottomRight := newBottomRightC.Add(map2d.NewVector2(-r, 0))
					bottomLeft := newBottomLeftC.Add(map2d.NewVector2(0, -r))

					if !field.InBounce(topRight) || !field.InBounce(bottomLeft) || !field.InBounce(bottomRight) {
						continue
					}
					if newTopLeftC == bottomLeft {
						break
					}

					// field.DebugPrint(func(c map2d.Cell) string {
					// 	var sb strings.Builder
					// 	if c.ExtractCoords() == newTopLeftC {
					// 		sb.WriteString("\033[30;47m")
					// 	} else if c.ExtractCoords() == newTopRightC {
					// 		sb.WriteString("\033[30;47m")
					// 	} else if c.ExtractCoords() == newBottomLeftC {
					// 		sb.WriteString("\033[30;47m")
					// 	} else if c.ExtractCoords() == newBottomRightC {
					// 		sb.WriteString("\033[30;47m")
					// 	}
					// 	if c.ExtractCoords() == topLeft {
					// 		sb.WriteString("\033[30;41m")
					// 	} else if c.ExtractCoords() == topRight {
					// 		sb.WriteString("\033[30;42m")
					// 	} else if c.ExtractCoords() == bottomLeft {
					// 		sb.WriteString("\033[30;43m")
					// 	} else if c.ExtractCoords() == bottomRight {
					// 		sb.WriteString("\033[30;44m")
					// 	}
					// 	sb.WriteByte(c.Value)
					// 	sb.WriteString("\033[0m")
					// 	return sb.String()
					// })
					trv := field.Get(topRight)
					blv := field.Get(bottomLeft)
					brv := field.Get(bottomRight)

					if trv.Value == '#' &&
						blv.Value == '#' &&
						brv.Value == '#' {
						count++
					}
				}
			}
		}
	}
	return count
}
