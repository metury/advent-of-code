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

func deepCopy(src [][]rune) [][]rune {
	dst := make([][]rune, len(src))
	// 2. Allocate and copy each inner slice independently
	for i := range src {
		dst[i] = make([]rune, len(src[i]))
		copy(dst[i], src[i])
	}
	return dst
}

func printResult(dur time.Duration, part, result int) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Yellow + fmt.Sprint(result) + Reset)
}

func readFile(filePath string) [][]rune {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	grid := strings.Split(strings.TrimSpace(string(content)), "\n")
	tmp := strings.Repeat("#", len(grid[0])+2)
	for i, line := range grid {
		grid[i] = "#" + line + "#"
	}
	grid = append([]string{tmp}, grid[:]...)
	grid = append(grid, tmp)
	res := [][]rune{}
	for i := range grid {
		res = append(res, []rune(grid[i]))
	}
	return res
}

func decideTile(grid [][]rune, i, j int) {
	if grid[i][j] == '.' {
		top_block := grid[i-1][j] == '#' || grid[i-1][j] == 'L' || grid[i-1][j] == 'J' || grid[i-1][j] == '-'
		bottom_block := grid[i+1][j] == '#' || grid[i+1][j] == 'F' || grid[i+1][j] == '7' || grid[i+1][j] == '-'
		left_block := grid[i][j-1] == '#' || grid[i][j-1] == '7' || grid[i][j-1] == 'J' || grid[i][j-1] == '|'
		right_block := grid[i][j+1] == '#' || grid[i][j+1] == 'L' || grid[i][j+1] == 'F' || grid[i][j+1] == '|'
		if top_block && bottom_block {
			grid[i][j] = '-'
		} else if top_block && left_block {
			grid[i][j] = 'F'
		} else if top_block && right_block {
			grid[i][j] = '7'
		} else if bottom_block && left_block {
			grid[i][j] = 'L'
		} else if bottom_block && right_block {
			grid[i][j] = 'J'
		} else if left_block && right_block {
			grid[i][j] = '|'
		}
		top_open := grid[i-1][j] == '|' || grid[i-1][j] == '7' || grid[i-1][j] == 'F'
		bottom_open := grid[i+1][j] == '|' || grid[i+1][j] == 'J' || grid[i+1][j] == 'L'
		left_open := grid[i][j-1] == '-' || grid[i][j-1] == 'F' || grid[i][j-1] == 'L'
		right_open := grid[i][j+1] == '-' || grid[i][j+1] == 'J' || grid[i][j+1] == '7'
		if left_open && right_open {
			grid[i][j] = '-'
		} else if bottom_open && right_open {
			grid[i][j] = 'F'
		} else if left_open && bottom_open {
			grid[i][j] = '7'
		} else if top_open && right_open {
			grid[i][j] = 'L'
		} else if left_open && top_open {
			grid[i][j] = 'J'
		} else if top_open && bottom_open {
			grid[i][j] = '|'
		}
		if grid[i][j] != '.' {
			decideTile(grid, i-1, j)
			decideTile(grid, i+1, j)
			decideTile(grid, i, j-1)
			decideTile(grid, i, j+1)
		}
	}
}

func guess(grid [][]rune) ([][]rune, bool) {
	best := [2]int{0, 0}
	var best_possibilities map[rune]bool
	best_val := 27
	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == '.' {
				top_block := grid[i-1][j] == '#' || grid[i-1][j] == 'L' || grid[i-1][j] == 'J' || grid[i-1][j] == '-'
				bottom_block := grid[i+1][j] == '#' || grid[i+1][j] == 'F' || grid[i+1][j] == '7' || grid[i+1][j] == '-'
				left_block := grid[i][j-1] == '#' || grid[i][j-1] == '7' || grid[i][j-1] == 'J' || grid[i][j-1] == '|'
				right_block := grid[i][j+1] == '#' || grid[i][j+1] == 'L' || grid[i][j+1] == 'F' || grid[i][j+1] == '|'
				top_open := grid[i-1][j] == '|' || grid[i-1][j] == '7' || grid[i-1][j] == 'F'
				bottom_open := grid[i+1][j] == '|' || grid[i+1][j] == 'J' || grid[i+1][j] == 'L'
				left_open := grid[i][j-1] == '-' || grid[i][j-1] == 'F' || grid[i][j-1] == 'L'
				right_open := grid[i][j+1] == '-' || grid[i][j+1] == 'J' || grid[i][j+1] == '7'
				possibillities := make(map[rune]bool)
				possibillities['7'] = !right_open && !top_open && !left_block && !bottom_block
				possibillities['J'] = !bottom_open && !right_open && !left_block && !top_block
				possibillities['F'] = !top_open && !left_open && !right_block && !bottom_block
				possibillities['-'] = !top_open && !bottom_open && !left_block && !right_block
				possibillities['|'] = !left_open && !right_open && !top_block && !bottom_block
				possibillities['L'] = !bottom_open && !left_open && !top_block && !right_block
				current_val := 0
				for _, val := range possibillities {
					if val {
						current_val += 1
					}
				}
				if current_val == 0 {
					return grid, false
				}
				if current_val < best_val {
					best = [2]int{i, j}
					best_possibilities = possibillities
					best_val = current_val
				}
			}
		}
	}
	finished, contains_loop := oneLoop(grid)
	if contains_loop && !finished {
		return grid, false
	} else if finished {
		return grid, finished
	}
	i := best[0]
	j := best[1]
	for key, val := range best_possibilities {
		if val {
			grid[i][j] = key
			cp_grid := deepCopy(grid)
			decideTile(grid, i-1, j)
			decideTile(grid, i+1, j)
			decideTile(grid, i, j-1)
			decideTile(grid, i, j+1)
			g, done := guess(grid)
			if done {
				return g, true
			} else {
				grid = cp_grid
				grid[i][j] = '.'
			}
		}
	}
	return grid, false
}

func oneLoop(grid [][]rune) (bool, bool) {
	length := 0
	var start [2]int
	for i, row := range grid {
		for j, elmt := range row {
			if elmt != '#' {
				length += 1
				start = [2]int{i, j}
			}
			if elmt == '.' {
				return false, false
			}
		}
	}
	visited := make(map[[2]int]bool)
	queue := [][2][2]int{{start, start}}
	for len(queue) > 0 {
		prev := queue[0]
		queue = queue[1:]
		top := prev[0]
		_, ok := visited[top]
		if ok {
			return length == len(visited), true
		}
		visited[top] = true
		last := prev[1]
		var neigh [2][2]int
		switch grid[top[0]][top[1]] {
		case '|':
			neigh = [2][2]int{
				{top[0] - 1, top[1]},
				{top[0] + 1, top[1]},
			}
		case '-':
			neigh = [2][2]int{
				{top[0], top[1] + 1},
				{top[0], top[1] - 1},
			}
		case 'F':
			neigh = [2][2]int{
				{top[0] + 1, top[1]},
				{top[0], top[1] + 1},
			}
		case '7':
			neigh = [2][2]int{
				{top[0], top[1] - 1},
				{top[0] + 1, top[1]},
			}
		case 'L':
			neigh = [2][2]int{
				{top[0] - 1, top[1]},
				{top[0], top[1] + 1},
			}
		case 'J':
			neigh = [2][2]int{
				{top[0] - 1, top[1]},
				{top[0], top[1] - 1},
			}
		}
		if neigh[0] == last {
			queue = append(queue, [2][2]int{neigh[1], top})
		} else {
			queue = append(queue, [2][2]int{neigh[0], top})
		}
	}
	return length == len(visited), true
}

func fill(grid [][]rune) {
	for i, row := range grid {
		for j := range row {
			decideTile(grid, i, j)
		}
	}
}

func printGrid(grid [][]rune) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
}

func compute(grid [][]rune) int {
	res := 0
	for i, row := range grid {
		for j, elmt := range row {
			mult := 1 + (i - 1) + (j-1)*1000
			switch elmt {
			case '|':
				res += 2 * mult
			case '-':
				res += 3 * mult
			case 'F':
				res += 5 * mult
			case '7':
				res += 7 * mult
			case 'L':
				res += 11 * mult
			case 'J':
				res += 13 * mult
			}

		}
	}
	return res
}

func partOne() {
	var result int
	start := time.Now()
	grid := readFile("INPUT")
	fill(grid)
	result = compute(grid)
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	var result int
	start := time.Now()
	grid := readFile("INPUT")
	fill(grid)
	g, _ := guess(grid)
	result = compute(g)
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "9 - Peaceful Parlor" + Reset)
	partOne()
	partTwo()
}
