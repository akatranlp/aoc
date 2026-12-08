package main

import (
	"aoc/lib/aoc"
	"aoc/lib/its"
	aocSlices "aoc/lib/slices"
	"aoc/lib/utils"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Day05 struct{}

var _ aoc.Problem = (*Day05)(nil)

var matcher = regexp.MustCompile(`\[(bksp|oct|[/*]?[0-9]|[0-9]->[0-9])\]`)

type OperandKind string
type BinOpKind string

const (
	OperandKindDigit   OperandKind = "digit"
	OperandKindBinOp   OperandKind = "binop"
	OperandKindReplace OperandKind = "replace"
	OperandKindOct     OperandKind = "oct"
	OperandKindBksp    OperandKind = "bksp"
)

const (
	BinOpKindMul BinOpKind = "mul"
	BinOpKindDiv BinOpKind = "div"
)

type Operand interface {
	Kind() OperandKind
	Exec([]int) []int
}

type BaseOperand struct {
	kind OperandKind
}

func NumToDigits(num int) []int {
	var nums []int
	if num == 0 {
		return []int{0}
	}

	for num > 0 {
		nums = append(nums, num%10)
		num = num / 10
	}
	slices.Reverse(nums)
	return nums
}

func DigitsToNum(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	var res int
	for _, n := range nums {
		res = res*10 + n
	}
	return res
}

func (o BaseOperand) Kind() OperandKind { return o.kind }
func (o BaseOperand) Exec(digits []int) []int {
	switch o.kind {
	case OperandKindBksp:
		if len(digits) == 1 {
			return []int{0}
		} else {
			res := make([]int, len(digits)-1)
			copy(res, digits)
			return res
		}
	case OperandKindOct:
		num := DigitsToNum(digits)
		octSrc := strconv.FormatInt(int64(num), 8)
		return NumToDigits(utils.MapStrToInt(octSrc))
	default:
		panic("Exec not defined")
	}
}

func NewOperand(kind OperandKind) BaseOperand {
	return BaseOperand{kind}
}

type OperandDigit struct {
	BaseOperand
	Digit int
}

func (o OperandDigit) Exec(digits []int) []int {
	if len(digits) == 1 && digits[0] == 0 {
		return []int{o.Digit}
	} else {
		res := make([]int, len(digits))
		copy(res, digits)
		return append(res, o.Digit)
	}
}

func NewDigitOperand(digit int) Operand {
	return OperandDigit{NewOperand(OperandKindDigit), digit}
}

type OperandBinOp struct {
	BaseOperand
	Digit int
	BinOp BinOpKind
}

func NewBinOpOperand(digit int, kind BinOpKind) Operand {
	return OperandBinOp{NewOperand(OperandKindBinOp), digit, kind}
}

func (o OperandBinOp) Exec(digits []int) []int {
	num := DigitsToNum(digits)
	switch o.BinOp {
	case BinOpKindMul:
		num = num * o.Digit
	case BinOpKindDiv:
		num = num / o.Digit
	}
	return NumToDigits(num)
}

type OperandReplace struct {
	BaseOperand
	DigitSrc int
	DigitDst int
}

func NewReplaceOperand(src, dst int) Operand {
	return OperandReplace{NewOperand(OperandKindReplace), src, dst}
}

func (o OperandReplace) Exec(digits []int) []int {
	res := make([]int, len(digits))
	for i, d := range digits {
		if d == o.DigitSrc {
			res[i] = o.DigitDst
		} else {
			res[i] = d
		}
	}
	return res
}

type Game struct {
	ops    []Operand
	digits []int
}

func (g *Game) Exec() int {
	for i, op := range g.ops {
		fmt.Printf("%d: %+v, %+v", i, op, g.digits)
		g.digits = op.Exec(g.digits)
		fmt.Printf(" => %+v\n", g.digits)
	}
	return DigitsToNum(g.digits)
}

func (*Day05) Part1(r io.Reader) int {
	data := strings.TrimSpace(string(utils.Must(io.ReadAll(r))))
	matches := matcher.FindAllStringSubmatch(data, -1)
	buttons := slices.Collect(its.Map(slices.Values(matches), func(s []string) string { return s[1] }))
	var ops []Operand

	for _, button := range buttons {
		if button == "oct" {
			ops = append(ops, NewOperand(OperandKindOct))
		} else if button == "bksp" {
			ops = append(ops, NewOperand(OperandKindBksp))
		} else if strings.HasPrefix(button, "*") {
			ops = append(ops, NewBinOpOperand(utils.MapByteToInt(button[1]), BinOpKindMul))
		} else if strings.HasPrefix(button, "/") {
			ops = append(ops, NewBinOpOperand(utils.MapByteToInt(button[1]), BinOpKindDiv))
		} else if strings.Contains(button, "->") {
			ops = append(ops, NewReplaceOperand(utils.MapByteToInt(button[0]), utils.MapByteToInt(button[3])))
		} else {
			ops = append(ops, NewDigitOperand(utils.MapByteToInt(button[0])))
		}
	}

	var games []Game

	for _, op1 := range ops {
		games = append(games, Game{[]Operand{op1}, []int{0}})
		for _, op2 := range ops {
			games = append(games, Game{[]Operand{op1, op2}, []int{0}})
			for _, op3 := range ops {
				games = append(games, Game{[]Operand{op1, op2, op3}, []int{0}})
			}
		}
	}

	resultSet := aocSlices.NewSet[int]()

	for _, game := range games {
		res := game.Exec()
		fmt.Printf("%+v => %d\n", game, res)
		resultSet.Set(res)
	}

	var res int
	for k := range resultSet {
		res += k
	}

	return res
}

func RecExec(digits []int, ops []Operand, visited aocSlices.Set[int]) {
	var count int
	for _, op := range ops {
		newDigits := op.Exec(digits)
		if len(newDigits) > 4 {
			newDigits = digits
		}
		if slices.Equal(newDigits, digits) {
			continue
		}
		num := DigitsToNum(newDigits)
		if visited.Has(num) {
			continue
		}
		visited.Set(num)
		RecExec(newDigits, ops, visited)
		count++
	}
	if count == 0 {
		return
	}
}

func (*Day05) Part2(r io.Reader) int {
	data := strings.TrimSpace(string(utils.Must(io.ReadAll(r))))
	matches := matcher.FindAllStringSubmatch(data, -1)
	buttons := slices.Collect(its.Map(slices.Values(matches), func(s []string) string { return s[1] }))
	var ops []Operand

	for _, button := range buttons {
		if button == "oct" {
			ops = append(ops, NewOperand(OperandKindOct))
		} else if button == "bksp" {
			ops = append(ops, NewOperand(OperandKindBksp))
		} else if strings.HasPrefix(button, "*") {
			ops = append(ops, NewBinOpOperand(utils.MapByteToInt(button[1]), BinOpKindMul))
		} else if strings.HasPrefix(button, "/") {
			ops = append(ops, NewBinOpOperand(utils.MapByteToInt(button[1]), BinOpKindDiv))
		} else if strings.Contains(button, "->") {
			ops = append(ops, NewReplaceOperand(utils.MapByteToInt(button[0]), utils.MapByteToInt(button[3])))
		} else {
			ops = append(ops, NewDigitOperand(utils.MapByteToInt(button[0])))
		}
	}

	resultSet := aocSlices.NewSet[int]()

	RecExec([]int{0}, ops, resultSet)

	var res int
	for k := range resultSet {
		res += k
	}

	return res
}
