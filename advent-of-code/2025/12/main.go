package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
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

type Present struct {
	points [3][3]bool
	size   int
}

func parse_present(input string) Present {
	p := Present{points: [3][3]bool{}, size: 0}
	lines := strings.Split(input, "\n")
	for i, line := range lines {
		for j, c := range line {
			p.points[i][j] = c == '#'
			if c == '#' {
				p.size += 1
			}
		}
	}
	return p
}

func (p *Present) rotate() {
	new_points := [3][3]bool{}
	for i := range p.points {
		for j := range p.points[i] {
			new_points[j][2-i] = p.points[i][j]
		}
	}
	p.points = new_points
}

type Space struct {
	width    int
	height   int
	counters []int
}

func parse_space(parts []string) Space {
	widht, _ := strconv.Atoi(parts[0])
	height, _ := strconv.Atoi(parts[1])
	counters := []int{}
	for _, c := range strings.Split(parts[2][1:], " ") {
		counter, _ := strconv.Atoi(c)
		counters = append(counters, counter)
	}
	return Space{widht, height, counters}
}

func readFile(filePath string) ([]Present, []Space) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	input := string(content)

	presents_r := regexp.MustCompile(`[0-9]+:([\.#\n]+)`)
	presents_m := presents_r.FindAllStringSubmatch(input, -1)
	presents := []Present{}
	for _, p := range presents_m {
		presents = append(presents, parse_present(strings.TrimSpace(p[1])))
	}

	spaces_r := regexp.MustCompile(`([0-9]+)x([0-9]+):([^\n]+)`)
	spaces_m := spaces_r.FindAllStringSubmatch(input, -1)
	spaces := []Space{}
	for _, s := range spaces_m {
		spaces = append(spaces, parse_space(s[1:]))
	}
	return presents, spaces
}

func simple_filter(presents []Present, space Space) bool {
	dimension := space.width * space.height
	sum := 0
	for i, p := range presents {
		sum += space.counters[i] * p.size
	}
	return sum < dimension
}

func fit(present Present, grid [][]bool, width, height int) ([][]bool, bool) {
	for i, o := range present.points {
		for j, l := range o {
			if i+height < len(grid) && j+width < len(grid[i+height]) {
				if grid[i+height][j+width] == l && l {
					return grid, false
				}
			} else {
				return grid, false
			}
		}
	}
	new_grid := make([][]bool, len(grid))
	for i := range grid {
		new_grid[i] = make([]bool, len(grid[i]))
		for j := range grid[i] {
			new_grid[i][j] = grid[i][j]
		}
	}
	for i, o := range present.points {
		for j, l := range o {
			new_grid[i+height][j+width] = l
		}
	}
	return new_grid, true
}

func test_grid(presents []Present, space Space, grid [][]bool, i int) bool {
	if i == len(space.counters) {
		return true
	}
	if space.counters[i] > 0 {
		p := presents[i]
		cont := false
		for r := 0; r < 4; r++ {
			p.rotate()
			for h := 0; h < space.height; h++ {
				for w := 0; w < space.width; w++ {
					g, fits := fit(p, grid, h, w)
					space.counters[i] -= 1
					if fits {
						cont = cont || test_grid(presents, space, g, i)
						if cont {
							return true
						}
					}
					space.counters[i] += 1
				}
			}
		}
	} else {
		return test_grid(presents, space, grid, i+1)
	}
	return false
}

func test(presents []Present, space Space, c chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	grid := make([][]bool, space.width)
	for i := range space.width {
		grid[i] = make([]bool, space.height)
	}
	if test_grid(presents, space, grid, 0) {
		c <- 1
	} else {
		c <- 0
	}
}

func partOne() {
	result := 0
	start := time.Now()
	presents, spaces := readFile("INPUT")
	c := make(chan int, len(spaces))
	var wg sync.WaitGroup
	for _, s := range spaces {
		if simple_filter(presents, s) {
			wg.Add(1)
			go test(presents, s, c, &wg)
		}
	}
	wg.Wait()
	close(c)
	for i := range c {
		result += i
	}
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	result := "Finish Decorating the North Pole"
	fmt.Println("Part 2: " + Yellow + result + Reset)
}

func main() {
	fmt.Println("Year " + Green + "2025" + Reset + " day " + Green + "12 - Christmas Tree Farm" + Reset)
	partOne()
	partTwo()
}
