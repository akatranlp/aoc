package main

import (
	"aoc/lib/aoc"
	"aoc/lib/its"
	"aoc/lib/ranges"
	"aoc/lib/utils"
	"io"
	"regexp"
	"slices"
)

type Day11 struct{}

type OperationKind string

const (
	OperationKindAdd OperationKind = "add"
	OperationKindSub OperationKind = "sub"
)

type CheckKind string

const (
	CheckKindGreater CheckKind = "greater"
	CheckKindLess    CheckKind = "less"
	CheckKindNone    CheckKind = "none"
)

type Operation struct {
	opKind     OperationKind
	value      int
	checkKind  CheckKind
	checkValue int
}

func (o Operation) Exec(acc int) int {
	if o.checkKind == CheckKindGreater &&
		acc <= o.checkValue {
		return acc
	}
	if o.checkKind == CheckKindLess &&
		acc >= o.checkValue {
		return acc
	}
	if o.opKind == OperationKindAdd {
		return acc + o.value
	} else {
		return o.value - acc
	}
}

func (o Operation) ExecRangeReverse(accRange ranges.Range) []ranges.Range {
	var beforeAccRange ranges.Range
	if o.opKind == OperationKindAdd {
		beforeAccRange = ranges.NewRange(accRange.Down-o.value, accRange.Up-o.value)
	} else {
		beforeAccRange = ranges.NewRange(o.value-accRange.Up, o.value-accRange.Down)
	}

	var res []ranges.Range

	switch o.checkKind {
	case CheckKindNone:
		res = []ranges.Range{beforeAccRange}
	case CheckKindGreater:
		beforeAccLess := beforeAccRange.SplitRange(o.checkValue)
		_ = accRange.SplitRange(o.checkValue)

		if beforeAccLess.Valid {
			res = append(res, beforeAccLess)
		}
		if accRange.Valid {
			res = append(res, accRange)
		}
	case CheckKindLess:
		_ = beforeAccRange.SplitRange(o.checkValue - 1)
		accRangeLess := accRange.SplitRange(o.checkValue - 1)

		if beforeAccRange.Valid {
			res = append(res, beforeAccRange)
		}
		if accRangeLess.Valid {
			res = append(res, accRangeLess)
		}
	}
	if len(res) == 0 {
		return res
		//panic(fmt.Sprintf("how did we end up here, %d, %d, %+v", acc, beforeAcc, o))
	}

	return ranges.MergeRanges(res)
}

func (o Operation) ExecReverse(acc int) []int {
	var beforeAcc int
	if o.opKind == OperationKindAdd {
		beforeAcc = acc - o.value
	} else {
		beforeAcc = o.value - acc
	}

	var res []int

	switch o.checkKind {
	case CheckKindNone:
		res = []int{beforeAcc}
	case CheckKindGreater:
		if beforeAcc > o.checkValue {
			res = append(res, beforeAcc)
		}
		if acc <= o.checkValue {
			res = append(res, acc)
		}
	case CheckKindLess:
		if beforeAcc < o.checkValue {
			res = append(res, beforeAcc)
		}
		if acc >= o.checkValue {
			res = append(res, acc)
		}
	}
	if len(res) == 0 {
		//panic(fmt.Sprintf("how did we end up here, %d, %d, %+v", acc, beforeAcc, o))
	}
	return res
}

var _ aoc.Problem = (*Day11)(nil)

var opKindAddChecker = regexp.MustCompile(`^acc = acc \+ (-?[0-9]+)`)
var opKindSubChecker = regexp.MustCompile(`^acc = (-?[0-9]+) - acc`)
var checkChecker = regexp.MustCompile(`if acc ([<>]) (-?[0-9]+)$`)

func (*Day11) Part1(r io.Reader) int {
	ops := slices.Collect(its.Map(its.Filter(its.ReaderToIter(r), its.FilterEmptyLines), func(line string) Operation {
		var value int
		var opKind OperationKind
		if opKindAddChecker.MatchString(line) {
			opKind = OperationKindAdd
			matches := opKindAddChecker.FindStringSubmatch(line)
			value = utils.MapStrToInt(matches[1])
		} else if opKindSubChecker.MatchString(line) {
			opKind = OperationKindSub
			matches := opKindSubChecker.FindStringSubmatch(line)
			value = utils.MapStrToInt(matches[1])
		} else {
			panic(line)
		}
		var checkKind CheckKind
		var checkValue int
		if checkChecker.MatchString(line) {
			matches := checkChecker.FindStringSubmatch(line)
			checkValue = utils.MapStrToInt(matches[2])
			if matches[1] == ">" {
				checkKind = CheckKindGreater
			} else {
				checkKind = CheckKindLess
			}
		} else {
			checkKind = CheckKindNone
		}
		return Operation{
			value:      value,
			opKind:     opKind,
			checkKind:  checkKind,
			checkValue: checkValue,
		}
	}))
	acc := 2026
	for _, op := range ops {
		acc = op.Exec(acc)
	}
	return acc
}

func (*Day11) Part2(r io.Reader) int {
	ops := slices.Collect(its.Map(its.Filter(its.ReaderToIter(r), its.FilterEmptyLines), func(line string) Operation {
		var value int
		var opKind OperationKind
		if opKindAddChecker.MatchString(line) {
			opKind = OperationKindAdd
			matches := opKindAddChecker.FindStringSubmatch(line)
			value = utils.MapStrToInt(matches[1])
		} else if opKindSubChecker.MatchString(line) {
			opKind = OperationKindSub
			matches := opKindSubChecker.FindStringSubmatch(line)
			value = utils.MapStrToInt(matches[1])
		} else {
			panic(line)
		}
		var checkKind CheckKind
		var checkValue int
		if checkChecker.MatchString(line) {
			matches := checkChecker.FindStringSubmatch(line)
			checkValue = utils.MapStrToInt(matches[2])
			if matches[1] == ">" {
				checkKind = CheckKindGreater
			} else {
				checkKind = CheckKindLess
			}
		} else {
			checkKind = CheckKindNone
		}
		return Operation{
			value:      value,
			opKind:     opKind,
			checkKind:  checkKind,
			checkValue: checkValue,
		}
	}))

	accs := []ranges.Range{ranges.NewRange(2026, 2026)}

	slices.Reverse(ops)
	for _, op := range ops {
		var numbers []ranges.Range
		for _, acc := range accs {
			nums := op.ExecRangeReverse(acc)
			numbers = append(numbers, nums...)
		}
		accs = ranges.MergeRanges(numbers)
	}

	var count int
	for _, r := range accs {
		if r.Valid {
			count += r.Up - r.Down + 1
		}
	}

	return count
}
