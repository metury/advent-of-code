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

type Point struct {
	x int
	y int
}

type Line struct {
	from Point
	to   Point
}

func inside_interval(interval [2]int, x int, strict bool) bool {
	if strict {
		return (interval[0] < x && x < interval[1]) || (interval[1] < x && x < interval[0])
	}
	return (interval[0] <= x && x <= interval[1]) || (interval[1] <= x && x <= interval[0])
}

func lines_cross(a, b Line, strict bool) bool {
	if a.from == b.from || a.from == b.to || a.to == b.from || a.to == b.to {
		return false
	}
	if a.from.x == a.to.x {
		if b.from.x == b.to.x {
			return false
		}
		return inside_interval([2]int{b.from.x, b.to.x}, a.from.x, strict) && inside_interval([2]int{a.from.y, a.to.y}, b.from.y, strict)
	} else {
		if b.from.y == b.to.y {
			return false
		}
		return inside_interval([2]int{b.from.y, b.to.y}, a.from.y, strict) && inside_interval([2]int{a.from.x, a.to.x}, b.from.x, strict)
	}
}

func readFile(filePath string) ([]Point, []Line) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	points := []Point{}
	lines := []Line{}
	r := regexp.MustCompile("([0-9]+),([0-9]+)")
	matches := r.FindAllStringSubmatch(string(content), -1)
	for _, match := range matches {
		x, _ := strconv.Atoi(match[1])
		y, _ := strconv.Atoi(match[2])
		points = append(points, Point{x: x,y: y})
	}
	for i := 0; i < len(points) - 1; i++ {
		lines = append(lines, Line{from: points[i], to: points[i+1]})
	}
	lines = append(lines, Line{from: points[0], to: points[len(points)-1]})
	return points, lines
}

func abs(val int) int {
	if val < 0 {
		return -val
	}
	return val
}

func area(a, b Point) int {
	return (1 + abs(a.x - b.x)) * (1 + abs(a.y - b.y))
}

func sign(x int) int {
	if x <= -1 {
		return -1
	} else if x >= 1 {
		return 1
	}
	return 0
}

func collision(line Line, edges []Line) bool {
	for i, e := range edges {
		for j, f := range edges {
			if j <= i {
				continue
			}
			if lines_cross(line, e, false) && lines_cross(line, f, false){
				return true
			}
		}
	}
	return false
}

func candidate(a,b Point, lines []Line) bool {
	edges := []Line{
		Line{from: a, to: Point{a.x, b.y}},
		Line{from: a, to: Point{b.x, a.y}},
		Line{from: b, to: Point{a.x, b.y}},
		Line{from: b, to: Point{b.x, a.y}},
	}
	for _, line := range lines {
		for _, edge := range edges {
			if lines_cross(line, edge, false) {
					return false
			}
		}
	}
	return true
}

func is_inside(point Point, lines []Line) bool {
	counter := 0
	line := Line{from: Point{x: 0, y: point.y}, to: point}
	for _, l := range lines {
		if lines_cross(l, line, false) {
			counter += 1
		}
	}
	fmt.Println(point, counter)
	return counter % 2 == 1
}

func mid_point(a, b Point) Point {
	return Point{x: (a.x+b.x) / 2,y: (a.y+b.y) / 2}
}

func partOne() {
	result := 0
	start := time.Now()
	points, _ := readFile("INPUT")
	for i, point := range points {
		for j := i+1; j < len(points); j++ {
			tmp := area(point, points[j])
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
	points, lines := readFile("TEST")
	for i, point := range points {
		for j := i+1; j < len(points); j++ {
			tmp := area(point, points[j])
			fmt.Println("testing", point, points[j])
			if tmp > result && is_inside(mid_point(point, points[j]), lines) {
				fmt.Println("candidate", point, points[j])
				if candidate(point, points[j], lines) {
					result = tmp
				}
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
