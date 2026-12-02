package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

const (
	Blue   = "\033[1;34m"
	Yellow = "\033[1;33m"
	Green  = "\033[1;32m"
	Reset  = "\033[0m"
)

func distances() map[[2]rune]int {
	sequence := "roygbv"
	distances := make(map[[2]rune]int)
	for i, val := range sequence {
		for j, sec_val := range sequence {
			dist := j - i
			if dist <= 0 {
				dist = len(sequence) + dist
			}
			distances[[2]rune{val, sec_val}] = dist
		}
	}
	return distances
}

func printResult(dur time.Duration, part, result int) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Yellow + fmt.Sprint(result) + Reset)
}

func readFile(filePath string) string {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	return string("r") + string(content)
}

func partOne() {
	result := 0
	start := time.Now()
	instr := readFile("INPUT")
	distances := distances()
	for i := range instr {
		if i+1 == len(instr) {
			continue
		}
		result += distances[[2]rune{rune(instr[i]), rune(instr[i+1])}]
	}
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	var result int
	start := time.Now()
	instr := readFile("INPUT")
	distances := distances()
	counter := make(map[rune]int)
	for _, val := range instr {
		c, ok := counter[val]
		if ok {
			counter[val] = c + 1
		} else {
			counter[val] = 1
		}
	}
	rev_sequence := "rvbgyo"
	instr = ""
	for _, sym := range rev_sequence {
		instr += strings.Repeat(string(sym), counter[sym])
	}
	for i := range instr {
		if i+1 == len(instr) {
			continue
		}
		result += distances[[2]rune{rune(instr[i]), rune(instr[i+1])}]
	}
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "2 - Fulminating Farmland" + Reset)
	partOne()
	partTwo()
}
