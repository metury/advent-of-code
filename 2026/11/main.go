package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	Blue   = "\033[1;34m"
	Yellow = "\033[1;33m"
	Green  = "\033[1;32m"
	Reset  = "\033[0m"
)

func printResult(dur time.Duration, part, result int) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Yellow + fmt.Sprint(result) + Reset)
}

type Interval struct {
	lower float64
	upper float64
}

func (in Interval) add(val float64) Interval {
	i := Interval{in.lower, in.upper}
	i.lower += val
	i.upper += val
	return i
}

func (in Interval) multiply(val float64) Interval {
	i := newInterval()
	i.upper, i.lower = val*in.upper, val*in.lower
	return i
}

func (in Interval) repair() Interval {
	if in.lower > in.upper || in.lower == math.Inf(1) || in.upper == math.Inf(-1) {
		in.lower, in.upper = in.upper, in.lower
	}
	return in
}

func newInterval() Interval {
	return Interval{lower: math.Inf(-1), upper: math.Inf(1)}
}

func (in Interval) contains(val float64) bool {
	return in.lower <= val && in.upper >= val
}

func (in Interval) nonEmpty() bool {
	return in.lower <= in.upper
}

func (in Interval) isOpen() bool {
	return in.lower == math.Inf(-1) && in.upper == math.Inf(1)
}

func (in Interval) intersection(i Interval) Interval {
	inn := newInterval()
	i.lower += 1
	i.upper -= 1
	inn.lower = max(in.lower, i.lower)
	inn.upper = min(in.upper, i.upper)
	return inn
}

func (in Interval) union(i Interval) Interval {
	inn := newInterval()
	inn.lower = min(in.lower, i.lower)
	inn.upper = max(in.upper, i.upper)
	return inn
}

func (in Interval) sub(smaller Interval) Interval {
	inn := newInterval()
	if smaller.lower != in.lower {
		inn.lower = in.lower
		inn.upper = smaller.lower - 1
	} else if smaller.upper != in.upper {
		inn.lower = smaller.upper + 1
		inn.upper = in.upper
	}
	return inn
}

type Instruction struct {
	mult       float64
	add        float64
	constraint Interval
}

func (i Instruction) process(val float64) float64 {
	if !i.constraint.contains(val) {
		return val
	}
	res := i.mult*val + i.add
	return res
}

func (i Instruction) process_intervals(res map[Interval]int) map[Interval]int {
	new_res := make(map[Interval]int)
	// fmt.Println(res)
	for interval, count := range res {
		inside := interval.intersection(i.constraint)
		if inside.nonEmpty() {
			inside_new := inside.multiply(i.mult).add(i.add).repair()
			val, ok := new_res[inside_new]
			if ok {
				new_res[inside_new] = val + count
			} else {
				new_res[inside_new] = count
			}
			outside := interval.sub(inside)
			if !i.constraint.isOpen() && !outside.isOpen() {
				val, ok := new_res[outside]
				if ok {
					new_res[outside] = val + count
				} else {
					new_res[outside] = count
				}
			}
		} else {
			val, ok := new_res[interval]
			if ok {
				new_res[interval] = val + count
			} else {
				new_res[interval] = count
			}
		}
	}
	return new_res
}

func parse(line string) Instruction {
	parts := strings.Split(line, " ")
	first := parts[2]
	op := parts[3]
	second := parts[4]
	mult := 1
	add := 0
	if first == "acc" {
		add, _ = strconv.Atoi(second)
		if op == "-" {
			add = -add
		}
	} else {
		add, _ = strconv.Atoi(first)
		if second == "-acc" {
			mult = -1
		}
		if op == "-" {
			mult *= -1
		}
	}
	constr := newInterval()
	if len(parts) > 5 {
		cond := parts[7]
		constr_val, _ := strconv.Atoi(parts[8])
		if cond == "<" {
			constr.upper = float64(constr_val)
		} else {
			constr.lower = float64(constr_val)
		}
	}
	return Instruction{float64(mult), float64(add), constr}
}

func readFile(filePath string) []Instruction {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	instructions := []Instruction{}
	for _, line := range lines {
		instructions = append(instructions, parse(line))
	}
	return instructions
}

func partOne() {
	var result float64
	start := time.Now()
	instructions := readFile("INPUT")
	result = 2026
	for _, i := range instructions {
		result = i.process(result)
	}
	end := time.Now()
	printResult(end.Sub(start), 1, int(result))
}

func partTwo() {
	var result int
	start := time.Now()
	instructions := readFile("INPUT")
	res := make(map[Interval]int)
	res[newInterval()] = 1
	for _, i := range instructions {
		res = i.process_intervals(res)
	}
	for key, count := range res {
		if key.contains(2026) {
			result += count
		}
	}
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "11 - Sprawling Warehouse" + Reset)
	partOne()
	partTwo()
}
