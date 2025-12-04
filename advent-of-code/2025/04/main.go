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

func printResult(dur time.Duration, part, result int) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Yellow + fmt.Sprint(result) + Reset)
}

func readFile(filePath string) [][]rune {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	plan := [][]rune{}
	for _, line := range lines {
		plan = append(plan, []rune(line))
	}
	return plan
}

func isForkliftAccessible(plan *[][]rune, x, y int) bool {
	neighbours := [][2]int{
		{x - 1, y},
		{x - 1, y - 1},
		{x - 1, y + 1},
		{x, y - 1},
		{x, y + 1},
		{x + 1, y - 1},
		{x + 1, y},
		{x + 1, y + 1},
	}
	counter := 0
	for _, neighbour := range neighbours {
		if neighbour[1] >= 0 && neighbour[0] >= 0 && neighbour[0] < len(*plan) && neighbour[1] < len((*plan)[0]) {
			if (*plan)[neighbour[1]][neighbour[0]] == '@' {
				counter += 1
			}
		}
	}
	return counter < 4
}

func partOne() {
	var result int
	start := time.Now()
	plan := readFile("INPUT")
	for y, line := range plan {
		for x, element := range line {
			if element == '@' && isForkliftAccessible(&plan, x, y) {
				result += 1
			}
		}
	}
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	var result int
	var last int
	start := time.Now()
	plan := readFile("INPUT")
	last = 0
	for {
		for y, line := range plan {
			for x, element := range line {
				if element == '@' && isForkliftAccessible(&plan, x, y) {
					plan[y][x] = '.'
					result += 1
				}
			}
		}
		if last == result {
			break
		}
		last = result
	}
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2025" + Reset + " day " + Green + "4 - Printing Department" + Reset)
	partOne()
	partTwo()
}
