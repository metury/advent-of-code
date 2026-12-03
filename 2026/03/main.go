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

func readFile(filePath string) []string {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	return lines
}

func partOne() {
	result := 0
	start := time.Now()
	lines := readFile("INPUT")
	for i := range lines {
		for j := range lines[i] {
			if lines[i][j] == '#' {
				for k := 1; k < len(lines)-i && k < len(lines[i])-j; k++ {
					if lines[i+k][j] == '#' && lines[i][j+k] == '#' && lines[i+k][j+k] == '#' {
						result += 1
					}
				}
			}
		}
	}
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	result := 0
	start := time.Now()
	lines := readFile("INPUT")
	for i := range lines {
		for j := range lines[i] {
			if lines[i][j] == '#' {
				for k := 1; k < len(lines) && k < len(lines[i]); k++ {
					for l := 0; l < len(lines) && l < len(lines[i]); l++ {
						indices := [][2]int{{i + k, j - l}, {i + l, j + k}, {i + k + l, j + k - l}}
						check := true
						for _, index := range indices {
							if index[0] < 0 || index[0] >= len(lines) || index[1] < 0 || index[1] >= len(lines[i]) {
								check = false
								continue
							}
							if lines[index[0]][index[1]] == '#' {
								check = check && true
							} else {
								check = false
							}
						}
						if check {
							result += 1
						}
					}
				}
			}
		}
	}
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "3 - Foggy Forest" + Reset)
	partOne()
	partTwo()
}
