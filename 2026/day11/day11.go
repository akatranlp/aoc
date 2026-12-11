package main

import (
	"aoc/lib/aoc"
	"aoc/lib/its"
	"aoc/lib/ranges"
	"aoc/lib/utils"
	"fmt"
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
		beforeAccRange = ranges.NewRange(o.value-accRange.Down, o.value-accRange.Up)
	}

	fmt.Printf("%s -> %s\n", beforeAccRange, accRange)

	var res []ranges.Range

	switch o.checkKind {
	case CheckKindNone:
		res = []ranges.Range{beforeAccRange}
	case CheckKindGreater:
		beforeAccLess := beforeAccRange.SplitRange(o.checkValue)
		accRangeLess := accRange.SplitRange(o.checkValue)

		fmt.Printf("greater: %s , %s -- %s , %s", beforeAccLess, beforeAccRange, accRangeLess, accRange)

		if beforeAccLess.Valid {
			res = append(res, beforeAccLess)
		}
		if accRange.Valid {
			res = append(res, accRange)
		}
	case CheckKindLess:
		fmt.Println(o.checkValue)
		beforeAccLess := beforeAccRange.SplitRange(o.checkValue - 1)
		accRangeLess := accRange.SplitRange(o.checkValue - 1)

		fmt.Printf("less: %s , %s -- %s , %s", beforeAccLess, beforeAccRange, accRangeLess, accRange)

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

	fmt.Println(res)
	fmt.Scanln()

	newRes := []ranges.Range{}

	for i := range res {
		for j := range newRes {
			if !res[i].Valid {
				break
			}
			newRes[j].CombineRanges(&res[i])
		}
		if res[i].Valid {
			newRes = append(newRes, res[i])
		}
	}

	fmt.Println(newRes)
	fmt.Scanln()

	return newRes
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
			for _, r := range nums {
				for _, rn := range numbers {
					if !r.Valid {
						break
					}
					rn.CombineRanges(&r)
				}
				if r.Valid {
					numbers = append(numbers, r)
				}
			}
		}
		accs = numbers
	}

	fmt.Println(accs)

	var count int
	for _, r := range accs {
		count += utils.Abs(r.Up, r.Down)
	}

	return count
}
