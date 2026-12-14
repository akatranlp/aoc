package main

import (
	"aoc/lib/aoc"
	"aoc/lib/its"
	"aoc/lib/utils"
	"io"
	"strings"
)

type Day04 struct{}

var _ aoc.Problem = (*Day04)(nil)

const chars = "roygbv"

func (*Day04) Part1(r io.Reader) int {
	count := 0
	for line := range its.Filter(its.ReaderToIter(r), its.FilterEmptyLines) {
		idx := strings.IndexAny(line, chars)
		if idx == -1 {
			count++
			continue
		}

		lineLen := len(line)
		for i := range lineLen {
			blockWidth := i + 1
			blockCount := lineLen / blockWidth
			if lineLen%blockWidth != 0 {
				blockCount++
			}
			blocks := make([]string, blockCount)

			for j := range blockCount {
				startIdx := j * blockWidth
				endIdx := min(lineLen, j*blockWidth+blockWidth)
				block := line[startIdx:endIdx]
				blocks[j] = block
			}

			found := true

			for j := range blockWidth {
				var mismatch bool
				var cur byte = '?'

				for _, block := range blocks {
					if j >= len(block) {
						continue
					}
					if block[j] == '?' || block[j] == cur {
						continue
					} else if cur == '?' {
						cur = block[j]
					} else {
						mismatch = true
						break
					}
				}

				if mismatch {
					found = false
					break
				}
			}

			if found {
				count += blockWidth
				break
			}
		}
	}
	return count
}

func (*Day04) Part2(r io.Reader) int {
	count := 0
	line := strings.ReplaceAll(strings.TrimSpace(string(utils.Must(io.ReadAll(r)))), "\n", "")

	lineLen := len(line)
	for i := range lineLen {
		blockWidth := i + 1
		blockCount := lineLen / blockWidth
		if lineLen%blockWidth != 0 {
			blockCount++
		}
		blocks := make([]string, blockCount)

		for j := range blockCount {
			startIdx := j * blockWidth
			endIdx := min(lineLen, j*blockWidth+blockWidth)
			block := line[startIdx:endIdx]
			blocks[j] = block
		}

		found := true

		for j := range blockWidth {
			var mismatch bool
			var cur byte = '?'

			for _, block := range blocks {
				if j >= len(block) {
					continue
				}
				if block[j] == '?' || block[j] == cur {
					continue
				} else if cur == '?' {
					cur = block[j]
				} else {
					mismatch = true
					break
				}
			}

			if mismatch {
				found = false
				break
			}
		}

		if found {
			count += blockWidth
			break
		}
	}
	return count
}
