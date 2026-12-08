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

func printResult(dur time.Duration, part int, result string) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Yellow + fmt.Sprint(result) + Reset)
}

func readFile(filePath string) (string, int, int) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	seed := strings.Split(lines[0], " ")[1]
	start, _ := strconv.Atoi(strings.Split(lines[1], " ")[2])
	length, _ := strconv.Atoi(strings.Split(lines[2], " ")[2])
	return seed, start, length
}

func computeIndex(seed string, position int) (int, int) {
	guess := float64(2*position - 2*len(seed) - 1)
	index := int(math.Ceil(math.Sqrt(guess)))
	smaller_length := len(seed) + (index*(index-1))/2
	for position <= smaller_length {
		index -= 1
		smaller_length = len(seed) + (index*(index-1))/2
	}
	return index, smaller_length
}

func traceBack(seed string, position int) rune {
	if position <= len(seed) {
		return rune(seed[position-1])
	}
	index, smaller_length := computeIndex(seed, position)
	offset := position - smaller_length
	new_pos := index + (index - offset)
	return traceBack(seed, new_pos)
}

func generate(seed string, start, length int) string {
	password := ""
	for i := range length {
		password = password + string(traceBack(seed, start+i))
	}
	return password
}

func partOne() {
	start := time.Now()
	seed, star, length := readFile("INPUT")
	result := generate(seed, star, length)
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	start := time.Now()
	seed, star, length := readFile("INPUT")
	result := generate(seed, star+100000000000000, length)
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "8 - Word Pass" + Reset)
	partOne()
	partTwo()
}
