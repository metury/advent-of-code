package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"regexp"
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

const (
	number = iota
	multiply
	divide
	replace
	octal
	backspace
)

type Button struct {
	buttonType int
	first      int
	second     int
}

func parseButton(str string) Button {
	re := regexp.MustCompile(`[0-9]+`)
	str_numbers := re.FindAllString(str, -1)
	numbers := []int{}
	for _, str_n := range str_numbers {
		num, _ := strconv.Atoi(str_n)
		numbers = append(numbers, num)
	}
	switch rune(str[1]) {
	case 'o':
		return Button{octal, 0, 0}
	case 'b':
		return Button{backspace, 0, 0}
	case '*':
		return Button{multiply, numbers[0], 0}
	case '/':
		return Button{divide, numbers[0], 0}
	default:
		if len(numbers) == 2 {
			return Button{replace, numbers[0], numbers[1]}
		} else {
			return Button{number, numbers[0], 0}
		}
	}
}

func readFile(filePath string) []Button {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	re := regexp.MustCompile(`\[[^\]]*\]`)
	matches := re.FindAllString(string(content), -1)
	buttons := []Button{}
	for _, match := range matches {
		buttons = append(buttons, parseButton(match))
	}
	return buttons
}

func pressButton(value int, button Button) int {
	switch button.buttonType {
	case number:
		return value*10 + button.first
	case multiply:
		return value * button.first
	case divide:
		return int(math.Floor(float64(value / button.first)))
	case replace:
		res, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(value), strconv.Itoa(button.first), strconv.Itoa(button.second)))
		return res
	case octal:
		res, _ := strconv.Atoi(strconv.FormatInt(int64(value), 8))
		return res
	case backspace:
		return int(math.Floor(float64(value / 10)))
	}
	return 0
}

type Entry struct {
	value int
	step  int
}

func search(buttons []Button, limit bool) []int {
	found := make(map[int]bool)
	queue := []Entry{{0, 0}}
	for len(queue) > 0 {
		top := queue[0]
		queue = queue[1:]
		above := top.step >= 3 && limit
		_, ok := found[top.value]
		found[top.value] = true
		if !(ok || above) {
			for _, button := range buttons {
				next := pressButton(top.value, button)
				if limit || next <= 9999 {
					queue = append(queue, Entry{next, top.step + 1})
				}
			}
		}
	}
	numbers := []int{}
	for key := range found {
		numbers = append(numbers, key)
	}
	return numbers
}

func partOne() {
	result := 0
	start := time.Now()
	buttons := readFile("INPUT")
	numbers := search(buttons, true)
	for _, number := range numbers {
		result += number
	}
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	var result int
	start := time.Now()
	buttons := readFile("INPUT")
	numbers := search(buttons, false)
	for _, number := range numbers {
		result += number
	}
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "5 - Rhythmic Factory" + Reset)
	partOne()
	partTwo()
}
