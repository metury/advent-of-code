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

func readFile(filePath string) ([][]bool, [2]int) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	var start [2]int
	plan := [][]bool{}
	for x, line := range lines {
		plan_line := make([]bool, len(line))
		for y, char := range line {
			if char == 'S' {
				start = [2]int{x, y}
			}
			plan_line[y] = char == '^'
		}
		plan = append(plan, plan_line)
	}
	return plan, start
}

func count_beams() ([]int, int) {
	plan, start_pos := readFile("INPUT")
	splits := 0
	current_line := make([]int, len(plan[start_pos[0]]))
	current_line[start_pos[1]] = 1
	for i := start_pos[0]; i < len(plan); i++ {
		next_line := make([]int, len(current_line))
		for j, element := range plan[i] {
			if current_line[j] > 0 {
				if element {
					splits += 1
					next_line[j-1] += current_line[j]
					next_line[j+1] += current_line[j]
				} else {
					next_line[j] += current_line[j]
				}
			}
		}
		current_line = next_line
	}
	return current_line, splits
}

func partOne() {
	var result int
	start := time.Now()
	_, result = count_beams()
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	var result int
	start := time.Now()
	line, _ := count_beams()
	for _, e := range line {
		result += e
	}
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2025" + Reset + " day " + Green + "7 - Laboratories" + Reset)
	partOne()
	partTwo()
}
