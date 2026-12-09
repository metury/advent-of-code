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

const (
	LR = iota
	UL
	UR
	UD
	LD
	RD
	BLOCK
	EMPTY
)

type Grid struct {
	grid [][]int
}

type coordinate struct {
	x int
	y int
}

func (c coordinate) up() coordinate {
	return coordinate{c.x - 1, c.y}
}

func (c coordinate) down() coordinate {
	return coordinate{c.x + 1, c.y}
}

func (c coordinate) left() coordinate {
	return coordinate{c.x, c.y - 1}
}

func (c coordinate) right() coordinate {
	return coordinate{c.x, c.y + 1}
}

func (c coordinate) neighbours(dir int) []coordinate {
	switch dir {
	case LR:
		return []coordinate{c.left(), c.right()}
	case UL:
		return []coordinate{c.left(), c.up()}
	case UR:
		return []coordinate{c.up(), c.right()}
	case UD:
		return []coordinate{c.up(), c.down()}
	case LD:
		return []coordinate{c.left(), c.down()}
	case RD:
		return []coordinate{c.down(), c.right()}
	default:
		return []coordinate{}
	}
}

func (g Grid) get(c coordinate) int {
	return g.grid[c.x][c.y]
}

func (g Grid) set(c coordinate, val int) {
	g.grid[c.x][c.y] = val
}

func printResult(dur time.Duration, part, result int) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Yellow + fmt.Sprint(result) + Reset)
}

func readFile(filePath string) Grid {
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
	res := [][]int{}
	for i := range grid {
		res = append(res, []int{})
		for j := range grid[i] {
			switch grid[i][j] {
			case '|':
				res[i] = append(res[i], UD)
			case '-':
				res[i] = append(res[i], LR)
			case '.':
				res[i] = append(res[i], EMPTY)
			case '#':
				res[i] = append(res[i], BLOCK)
			case 'L':
				res[i] = append(res[i], UR)
			case 'J':
				res[i] = append(res[i], UL)
			case '7':
				res[i] = append(res[i], LD)
			case 'F':
				res[i] = append(res[i], RD)
			}
		}
	}
	return Grid{res}
}

func decideTile(grid Grid, c coordinate) {
	if grid.get(c) == EMPTY {
		top_block := grid.get(c.up()) == BLOCK || grid.get(c.up()) == UR || grid.get(c.up()) == UL || grid.get(c.up()) == LR
		bottom_block := grid.get(c.down()) == BLOCK || grid.get(c.down()) == RD || grid.get(c.down()) == LD || grid.get(c.down()) == LR
		left_block := grid.get(c.left()) == BLOCK || grid.get(c.left()) == LD || grid.get(c.left()) == UL || grid.get(c.left()) == UD
		right_block := grid.get(c.right()) == BLOCK || grid.get(c.right()) == UR || grid.get(c.right()) == RD || grid.get(c.right()) == UD
		if top_block && bottom_block {
			grid.set(c, LR)
		} else if top_block && left_block {
			grid.set(c, RD)
		} else if top_block && right_block {
			grid.set(c, LD)
		} else if bottom_block && left_block {
			grid.set(c, UR)
		} else if bottom_block && right_block {
			grid.set(c, UL)
		} else if left_block && right_block {
			grid.set(c, UD)
		}
		top_open := grid.get(c.up()) == RD || grid.get(c.up()) == LD || grid.get(c.up()) == UD
		bottom_open := grid.get(c.down()) == UR || grid.get(c.down()) == UL || grid.get(c.down()) == UD
		left_open := grid.get(c.left()) == UR || grid.get(c.left()) == RD || grid.get(c.left()) == LR
		right_open := grid.get(c.right()) == UL || grid.get(c.right()) == LD || grid.get(c.right()) == LR
		if left_open && right_open {
			grid.set(c, LR)
		} else if bottom_open && right_open {
			grid.set(c, RD)
		} else if left_open && bottom_open {
			grid.set(c, LD)
		} else if top_open && right_open {
			grid.set(c, UR)
		} else if left_open && top_open {
			grid.set(c, UL)
		} else if top_open && bottom_open {
			grid.set(c, UD)
		}
		if grid.get(c) != EMPTY {
			decideTile(grid, c.up())
			decideTile(grid, c.down())
			decideTile(grid, c.left())
			decideTile(grid, c.right())
		}
	}
}

func fill(grid Grid) {
	for i, row := range grid.grid {
		for j := range row {
			decideTile(grid, coordinate{i, j})
		}
	}
}

func printGrid(grid [][]rune) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
}

func compute(grid Grid) int {
	res := 0
	for i, row := range grid.grid {
		for j, elmt := range row {
			mult := 1 + (i - 1) + (j-1)*1000
			switch elmt {
			case UD:
				res += 2 * mult
			case LR:
				res += 3 * mult
			case RD:
				res += 5 * mult
			case LD:
				res += 7 * mult
			case UR:
				res += 11 * mult
			case UL:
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
	grid := readFile("TEST")
	fill(grid)
	result = compute(grid)
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "9 - Peaceful Parlor" + Reset)
	partOne()
	partTwo()
}
