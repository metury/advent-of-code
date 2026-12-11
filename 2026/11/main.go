package main

import (
	"fmt"
	"log"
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

type extInt struct {
	value    int
	infinite bool
}

func (x extInt) more(val int) bool {
	if x.infinite {
		return true
	}
	return val <= x.value
}

func (x extInt) less(val int) bool {
	if x.infinite {
		return true
	}
	return val >= x.value
}

type Interval struct {
	lower extInt
	upper extInt
}

func newInterval() Interval {
	return Interval{lower: extInt{infinite: true}, upper: extInt{infinite: true}}
}

func newIntervalLower(lower int) Interval {
	return Interval{lower: extInt{value: lower}, upper: extInt{infinite: true}}
}

func newIntervalUpper(upper int) Interval {
	return Interval{lower: extInt{infinite: true}, upper: extInt{value: upper}}
}

func (in Interval) contains(val int) bool {
	return in.lower.less(val) && in.upper.more(val)
}

func (in Interval) nonEmpty() bool {
	if in.lower.infinite || in.upper.infinite {
		return true
	}
	return in.lower.value <= in.upper.value
}

func (in Interval) isOpen() bool {
	return in.lower.infinite && in.upper.infinite
}

func (in Interval) inverse() Interval {
	if in.lower.infinite {
		return Interval{upper: extInt{infinite: true}, lower: extInt{value: in.upper.value + 1}}
	} else {
		return Interval{lower: extInt{infinite: true}, upper: extInt{value: in.lower.value - 1}}
	}
}

func (in Interval) intersection(i Interval) Interval {
	inn := newInterval()
	if in.lower.infinite {
		inn.lower = i.lower
	} else if i.lower.infinite {
		inn.lower = in.lower
	} else {
		inn.lower = extInt{value: max(in.lower.value, i.lower.value)}
	}
	if in.upper.infinite {
		inn.upper = i.upper
	} else if i.upper.infinite {
		inn.upper = in.upper
	} else {
		inn.upper = extInt{value: min(in.upper.value, i.upper.value)}
	}
	return inn
}

func (in Interval) union(i Interval) Interval {
	inn := newInterval()
	if in.lower.infinite || i.lower.infinite {
		inn.lower.infinite = true
	} else {
		inn.lower = extInt{value: min(in.lower.value, i.lower.value)}
	}
	if in.upper.infinite || i.upper.infinite {
		inn.upper.infinite = true
	} else {
		inn.upper = extInt{value: max(in.upper.value, i.upper.value)}
	}
	return inn
}

type Instruction struct {
	mult       int
	add        int
	constraint Interval
}

type Result struct {
	value    int
	interval Interval
}

func (r Result) print() {
	fmt.Print("VALUE: ")
	fmt.Println(r.value)
	fmt.Print(" INTERVAL:")
	fmt.Println(r.interval)
}

func (i Instruction) process(val int) int {
	if !i.constraint.contains(val) {
		return val
	}
	res := i.mult*val + i.add
	return res
}

func (i Instruction) reverse_process(res map[int]Interval) map[int]Interval {
	new_res := make(map[int]Interval)
	for key, interval := range res {
		value := (key - i.add) * i.mult
		last_interval, ok := new_res[value]
		fmt.Println(key, interval)
		if i.constraint.contains(value) {
			new_res[value] = newInterval()
		}
		if !i.constraint.isOpen() {
			new_interval := i.constraint.inverse().intersection(interval)
			if new_interval.nonEmpty() && new_interval.contains(key) {
				if ok {
					new_res[key] = new_interval.union(last_interval)
				} else {
					new_res[key] = new_interval
				}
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
	constr := Interval{lower: extInt{infinite: true}, upper: extInt{infinite: true}}
	if len(parts) > 5 {
		cond := parts[7]
		constr_val, _ := strconv.Atoi(parts[8])
		if cond == "<" {
			constr.upper = extInt{value: constr_val - 1, infinite: false}
		} else {
			constr.lower = extInt{value: constr_val + 1, infinite: false}
		}
	}
	return Instruction{mult, add, constr}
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
	var result int
	start := time.Now()
	instructions := readFile("INPUT")
	result = 2026
	for _, i := range instructions {
		result = i.process(result)
	}
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	var result int
	start := time.Now()
	instructions := readFile("TEST")
	res := make(map[int]Interval)
	res[2026] = newInterval()
	for i := len(instructions) - 1; i >= 0; i-- {
		fmt.Println(i, len(res))
		res = instructions[i].reverse_process(res)
	}
	result = len(res)
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "11 - Sprawling Warehouse" + Reset)
	partOne()
	partTwo()
}
