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

func (l *Line) contains(point Point) bool {
	if l.from.x == l.to.x {
		if point.x == l.from.x {
			return (l.from.y <= point.y && point.y <= l.to.y) || (l.to.y <= point.y && point.y <= l.from.y)
		}
	} else {
		if point.y == l.from.y {
			return (l.from.x <= point.x && point.x <= l.to.x) || (l.to.x <= point.x && point.x <= l.from.x)
		}
	}
	return false
}

func (l *Line) cross(other Line) bool {
	if l.from.x == l.to.x {
		if other.from.y == other.to.y {
			p := Point{x: l.from.x, y: other.from.y}
			return l.contains(p) && other.contains(p)
		}
	} else {
		if other.from.x == other.to.x {
			p := Point{x: other.from.x, y: l.from.y}
			return l.contains(p) && other.contains(p)
		}
	}
	return false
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
		points = append(points, Point{x: x, y: y})
	}
	for i := 0; i < len(points)-1; i++ {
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
	return (1 + abs(a.x-b.x)) * (1 + abs(a.y-b.y))
}

func inside_rectangle(a, b, p Point) bool {
	if (a.x < p.x && p.x < b.x) || (a.x > p.x && p.x > b.x) {
		return (a.y < p.y && p.y < b.y) || (a.y > p.y && p.y > b.y)
	}
	return false
}

func rectangle(a, b Point, lines []Line) bool {
	edges := []Line{
		Line{from: a, to: Point{a.x, b.y}},
		Line{from: a, to: Point{b.x, a.y}},
		Line{from: b, to: Point{a.x, b.y}},
		Line{from: b, to: Point{b.x, a.y}},
	}
	found := make(map[Line]bool)
	for _, e := range edges {
		_, ok := found[Line{from: e.to, to: e.from}]
		if e.from != e.to && !ok {
			found[e] = true
		}
	}
	edges = []Line{}
	for e := range found {
		edges = append(edges, e)
	}
	if len(edges) == 1 { // common row or column
		return true
	}
	for _, line := range lines {
		counter := 0
		for _, e := range edges {
			if e.cross(line) && a != line.from && a != line.to && b != line.from && b != line.to {
				counter += 1
				if inside_rectangle(a, b, line.from) || inside_rectangle(a, b, line.to) {
					return false
				}
			}
		}
		if counter >= 2 {
			return false
		}
	}
	return inside_body(mid_point(a, b), lines)
}

func inside_body(point Point, lines []Line) bool {
	counter := 0
	line := Line{from: Point{x: 0, y: point.y}, to: point}
	for _, l := range lines {
		if l.contains(point) {
			continue
		}
		if l.cross(line) {
			counter += 1
		}
	}
	return counter%2 == 1
}

func mid_point(a, b Point) Point {
	return Point{x: (a.x + b.x) / 2, y: (a.y + b.y) / 2}
}

func partOne() {
	result := 0
	start := time.Now()
	points, _ := readFile("INPUT")
	for i, point := range points {
		for j := i + 1; j < len(points); j++ {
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
	points, lines := readFile("INPUT")
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			tmp := area(points[i], points[j])
			if tmp > result && rectangle(points[i], points[j], lines) {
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
