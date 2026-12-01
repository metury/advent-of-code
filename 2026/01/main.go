package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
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

type entry struct {
	key   int
	value int
}

func printResult(dur time.Duration, part, result int) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Yellow + fmt.Sprint(result) + Reset)
}

func readFile(filePath string) []entry {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	str_numbers := strings.Split(string(content), "\n")
	numbers := make(map[int]int)
	for _, str_n := range str_numbers {
		num, _ := strconv.Atoi(str_n)
		if num == 0 {
			continue
		}
		val, ok := numbers[num]
		if ok {
			numbers[num] = val + 1
		} else {
			numbers[num] = 1
		}
	}
	array := make([]entry, 0, len(numbers))
	for key, value := range numbers {
		array = append(array, entry{key, value})
	}
	slices.SortFunc(array, func(a, b entry) int {
		return -cmp.Compare(a.value, b.value)
	})
	return array
}

func partOne() {
	var result int
	start := time.Now()
	array := readFile("INPUT")
	result = array[0].key * array[1].key * array[2].key
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	var result int
	start := time.Now()
	array := readFile("INPUT")
	l := len(array)
	result = array[l-1].key * array[l-2].key * array[l-3].key
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "1 - Dusty Shed" + Reset)
	partOne()
	partTwo()
}
