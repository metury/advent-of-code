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

func flipHorizontal(matrix [][]int) {
	for i := range matrix {
		for left, right := 0, len(matrix[i])-1; left < right; left, right = left+1, right-1 {
			matrix[i][left], matrix[i][right] = matrix[i][right], matrix[i][left]
		}
	}
}

func rotateClockwise(matrix [][]int) {
	n := len(matrix)

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			matrix[i][j], matrix[j][i] = matrix[j][i], matrix[i][j]
		}
	}

	for i := 0; i < n; i++ {
		for left, right := 0, n-1; left < right; left, right = left+1, right-1 {
			matrix[i][left], matrix[i][right] = matrix[i][right], matrix[i][left]
		}
	}
}

func printResult(dur time.Duration, part, result int) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Yellow + fmt.Sprint(result) + Reset)
}

func printResults(dur time.Duration, part int, result string) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Yellow + fmt.Sprint(result) + Reset)
}

func readFile(filePath string) map[int][]int {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	links := make(map[int][]int)
	for _, line := range lines {
		parts := strings.Split(line, "-")
		source, _ := strconv.Atoi(parts[0])
		link, ok := links[source]
		if !ok {
			link = []int{}
		}
		targets := strings.Split(parts[1], ",")
		for _, target := range targets {
			t, _ := strconv.Atoi(target)
			link = append(link, t)
			reverse, ok := links[t]
			if !ok {
				reverse = []int{}
			}
			reverse = append(reverse, source)
			links[t] = reverse
		}
		links[source] = link
	}
	return links
}

func reconstruct(links map[int][]int) [][]int {
	corners := make(map[int]bool)
	rows := make(map[int]bool)
	length := int(math.Sqrt(float64(len(links))))
	grid := make([][]int, length)
	for i := range grid {
		grid[i] = make([]int, length)
	}
	for source, targets := range links {
		if len(targets) == 2 {
			corners[source] = true
		} else if len(targets) == 3 {
			rows[source] = true
		}
	}
	// First corner.
	for key := range corners {
		grid[0][0] = key
		grid[0][1] = links[key][0]
		grid[1][0] = links[key][1]
		break
	}
	// First row.
	for i := 1; i < length-1; i++ {
		targets := links[grid[0][i]]
		for _, t := range targets {
			_, ok := rows[t]
			_, cc := corners[t]
			if ok && grid[0][i-1] != t {
				grid[0][i+1] = t
			} else if !ok && !cc {
				grid[1][i] = t
			}
		}
	}
	// Second corner.
	cor := links[grid[0][length-2]]
	for _, v := range cor {
		_, ok := corners[v]
		if ok && grid[0][length-3] != v {
			grid[0][length-1] = v
			last := links[v]
			for _, l := range last {
				if l != grid[0][length-2] {
					grid[1][length-1] = l
				}
			}
		}
	}
	// Rest.
	for i := 1; i < length-1; i++ {
		for j := range length {
			value := grid[i][j]
			link := links[value]
			neighbours := [][2]int{{i - 1, j}, {i, j - 1}, {i, j + 1}}
			neigh_values := make(map[int]bool)
			for _, neigh := range neighbours {
				if neigh[0] >= 0 && neigh[1] >= 0 && neigh[1] < length {
					neigh_values[grid[neigh[0]][neigh[1]]] = true
				}
			}
			for _, cand := range link {
				_, ok := neigh_values[cand]
				if !ok {
					grid[i+1][j] = cand
				}
			}
		}
	}
	return grid
}

func test(grid [][]int) string {
	coord_1 := [2]int{}
	coord_2 := [2]int{}
	coord_3 := [2]int{}
	coord_2026 := [2]int{}

	for i := range grid {
		for j := range grid {
			if grid[i][j] == 2026 {
				coord_2026 = [2]int{i, j}
			} else if grid[i][j] == 1 {
				coord_1 = [2]int{i, j}
			} else if grid[i][j] == 2 {
				coord_2 = [2]int{i, j}
			} else if grid[i][j] == 3 {
				coord_3 = [2]int{i, j}
			}
		}
	}
	if 47-coord_1[0] == 29-coord_2[0] && 47-coord_1[0] == 56-coord_3[0] && 30-coord_1[1] == 59-coord_2[1] && 30-coord_1[1] == 35-coord_3[1] {
		return fmt.Sprintf("%d,%d", 47-coord_1[0]+coord_2026[0], 30-coord_1[1]+coord_2026[1])
	}
	return ""
}

func partOne() {
	var result int
	start := time.Now()
	links := readFile("INPUT")
	grid := reconstruct(links)
	le := len(grid) / 2
	result = grid[le][le]
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	result := ""
	start := time.Now()
	grid := [][]int{}
	links := readFile("INPUT")
	grid = reconstruct(links)
	for i := 0; i < 4; i++ {
		flipHorizontal(grid)
		result = test(grid)
		if result != "" {
			break
		}
		flipHorizontal(grid)
		rotateClockwise(grid)
		result = test(grid)
		if result != "" {
			break
		}
	}

	end := time.Now()
	printResults(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "6 - Obscured Airfield" + Reset)
	partOne()
	partTwo()
}
