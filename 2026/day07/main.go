package main

import (
	"aoc/lib/utils"
	"fmt"
	"io"
	"os"
	"time"
)

func main() {
	day07 := &Day07{}
	Run("2026/day07/input.txt", day07)
}

func Run(fileName string, p *Day07, problems ...int) {
	file := utils.Must(os.Open(fileName))
	defer file.Close()

	if len(problems) == 0 {
		run1(file, p)
		file.Seek(0, io.SeekStart)
		run2(file, p)
	} else {
		switch problems[0] {
		case 1:
			run1(file, p)
		case 2:
			run2(file, p)
		default:
			panic("false problem number")
		}
	}
}

func run1(r io.Reader, p *Day07) {
	start := time.Now()
	answer := p.Part1(r)
	duration := time.Since(start)
	fmt.Printf("Part1: %s - elapsed: %s\n", answer, duration)
}

func run2(r io.Reader, p *Day07) {
	start := time.Now()
	answer := p.Part2(r)
	duration := time.Since(start)
	fmt.Printf("Part2: %s - elapsed: %s\n", answer, duration)
}
