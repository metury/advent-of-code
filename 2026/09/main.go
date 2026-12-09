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
	printGrid(grid)
	result = compute(grid)
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	var result int
	start := time.Now()
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "9 - Peaceful Parlor" + Reset)
	partOne()
	partTwo()
}
