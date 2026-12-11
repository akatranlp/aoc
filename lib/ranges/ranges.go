package ranges

import (
	"aoc/lib/its"
	"cmp"
	"fmt"
	"slices"
)

type Range struct {
	Down  int
	Up    int
	Valid bool
}

func NewRangeCount(from, count int) Range {
	return Range{from, from + count - 1, true}
}

func (r Range) String() string {
	if !r.Valid {
		return "(invalid)"
	}
	return fmt.Sprintf("%d-%d", r.Down, r.Up)
}

func NewRange(down, up int) Range {
	return Range{down, up, true}
}

func (r *Range) InRange(v int) bool {
	return v >= r.Down && v <= r.Up
}

// Combines only overlapping ranges
func (r *Range) CombineRanges(v *Range) *Range {
	if v.Down <= r.Down && v.Up >= r.Down ||
		r.Down <= v.Down && r.Up >= v.Down ||
		v.Up >= r.Up && v.Down <= r.Up ||
		r.Up >= v.Up && r.Down <= v.Up {
		r.Down = min(r.Down, v.Down)
		r.Up = max(r.Up, v.Up)
		v.Valid = false
	}
	return v
}

// MergeRanges merges overlapping and directly adjacent ranges.
func MergeRanges(in []Range) []Range {
	valid := slices.Collect(its.Filter(slices.Values(in), func(r Range) bool { return r.Valid }))
	if len(valid) == 0 {
		return valid
	}

	slices.SortFunc(valid, func(a, b Range) int {
		return cmp.Compare(a.Down, b.Down)
	})

	out := []Range{valid[0]}
	for _, r := range valid[1:] {
		last := &out[len(out)-1]
		if r.Down <= last.Up+1 { // overlapping or adjacent
			last.Up = max(last.Up, r.Up)
		} else {
			out = append(out, r)
		}
	}
	return out
}

type states int

const (
	FullOuter states = iota
	FullInnerLeft
	FullInnerRight
	ConnectLeft
	ConnectRight
)

func (r *Range) RangeInRange(v *Range) states {
	if r.Up < v.Down || r.Down > v.Up {
		return FullOuter
	} else if r.Up > v.Down && r.Down < v.Up {
		return FullInnerLeft
	} else if v.Up > r.Down && v.Down < r.Up {
		return FullInnerLeft
	} else if r.Down < v.Down && r.Up > v.Down {
		return ConnectLeft
	} else if r.Up > v.Up && r.Down < v.Up {
		return ConnectRight
	}
	panic("unreachable")
}

func (r *Range) SplitRange(left int) Range {
	if !r.Valid || r.Up <= left {
		return Range{}
	}
	if r.Down > left {
		res := *r
		r.Valid = false
		return res
	}
	res := NewRange(left+1, r.Up)
	r.Up = left
	return res
}
