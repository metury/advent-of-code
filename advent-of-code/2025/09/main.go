package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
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

func readFile(filePath string) [][2]int {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	red_points := [][2]int{}
	r := regexp.MustCompile("([0-9]+),([0-9]+)")
	matches := r.FindAllStringSubmatch(string(content), -1)
	for _, line := range matches {
		x, _ := strconv.Atoi(line[1])
		y, _ := strconv.Atoi(line[2])
		red_points = append(red_points, [2]int{x,y})
	}
	return red_points
}

func abs(val int) int {
	if val < 0 {
		return -val
	}
	return val
}

func area(x, y [2]int) int {
	return (1 + abs(x[0] - y[0])) * (1 + abs(x[1] - y[1]))
}

func sign(x int) int {
	if x <= -1 {
		return -1
	} else if x >= 1 {
		return 1
	}
	return 0
}

func direction(x, y [2]int) [2]int {
	return [2]int{sign(y[0] - x[0]), sign(y[1] - x[1])}
}

func match(dir1, dir2 [2]int) bool {
	if dir1 == dir2 {
		return true
	}
	if dir1[0] == dir2[0] && dir2[1] == 0 {
		return true
	}
	return dir1[1] == dir2[1] && dir2[0] == 0
}

func interval(a [2]int, x int) bool {
	if a[0] < x && x < a[1] {
		return true
	}
	return a[0] > x && x > a[1]
}

func inside(a,b, x [2]int) bool {
	return interval([2]int{a[0], b[0]}, x[0]) && interval([2]int{a[1], b[1]}, x[1])
}

func convex(x, y [2]int, points [][2]int) bool {
	d := direction(x, y)
	d1 := [2]int{d[1], -d[0]}
	d2 := [2]int{-d1[0], -d1[1]}
	o1 := false
	o2 := false
	for _, point := range points {
		if point == x || point == y {
			continue
		}
		o1 = o1 || (match(d1, direction(x, point)) && match(d1, direction(y, point)))
		o2 = o2 || (match(d2, direction(x, point)) && match(d2, direction(y, point)))
		if inside(x,y, point) {
			return false
		}
	}
	return o1 && o2
}

func partOne() {
	result := 0
	start := time.Now()
	red_points := readFile("INPUT")
	for i, point := range red_points {
		for j := i+1; j < len(red_points); j++ {
			tmp := area(point, red_points[j])
			if tmp > result {
				result = tmp
			}
		}
	}
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	result := 0
	start := time.Now()
	red_points := readFile("INPUT")
	red_points = append(red_points, red_points[0], red_points[1])
	for i, point := range red_points {
		for j := i+1; j < len(red_points); j++ {
			tmp := area(point, red_points[j])
			if convex(point, red_points[j], red_points) && tmp > result {
				result = tmp
			}
		}
	}
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2025" + Reset + " day " + Green + "9 - Movie Theater" + Reset)
	partOne()
	partTwo()
}
