package main

import (
	"fmt"
	"log"
	"os"
	"slices"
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
	return strings.Split(strings.TrimSpace(string(content)), "\n")
}

func isSame(a, b rune) bool {
	return a == b || a == '?' || b == '?'
}

func chunkString(s string, chunkSize int) []string {
	runes := []rune(s)
	var chunks []string

	for chunk := range slices.Chunk(runes, chunkSize) {
		chunks = append(chunks, string(chunk))
	}
	return chunks
}

func compute(barcodes []string) int {
	result := 0
	for _, code := range barcodes {
		for i := 1; i <= len(code); i++ {
			chunks := chunkString(code, i)
			check := true
		OuterLoop:
			for l := range chunks {
				for k := l + 1; k < len(chunks); k++ {
					for j := 0; j < len(chunks[l]) && j < len(chunks[k]); j++ {
						if isSame(rune(chunks[l][j]), rune(chunks[k][j])) {
							check = check && true
						} else {
							check = false
							break OuterLoop
						}
					}
				}
			}
			if check {
				result += i
				break
			}
		}
	}
	return result
}

func partOne() {
	result := 0
	start := time.Now()
	barcodes := readFile("INPUT")
	result = compute(barcodes)
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	result := 0
	start := time.Now()
	barcodes := readFile("INPUT")
	line := strings.Join(barcodes, "")
	result = compute([]string{line})
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "4 - Perilous Pier" + Reset)
	partOne()
	partTwo()
}
