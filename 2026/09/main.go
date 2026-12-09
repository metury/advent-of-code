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

func (g Grid) copy() Grid {
	grid := [][]int{}
	for i, row := range g.grid {
		grid = append(grid, []int{})
		for _, elmt := range row {
			grid[i] = append(grid[i], elmt)
		}
	}
	return Grid{grid}
}

func (g Grid) set(c coordinate, val int) {
	g.grid[c.x][c.y] = val
}

func (g Grid) possible(c coordinate) []int {
	tmp := make(map[int]bool)
	tmp[LR] = true
	tmp[UD] = true
	tmp[LD] = true
	tmp[RD] = true
	tmp[UL] = true
	tmp[UR] = true
	top_block := g.get(c.up()) == BLOCK || g.get(c.up()) == UR || g.get(c.up()) == UL || g.get(c.up()) == LR
	bottom_block := g.get(c.down()) == BLOCK || g.get(c.down()) == RD || g.get(c.down()) == LD || g.get(c.down()) == LR
	left_block := g.get(c.left()) == BLOCK || g.get(c.left()) == LD || g.get(c.left()) == UL || g.get(c.left()) == UD
	right_block := g.get(c.right()) == BLOCK || g.get(c.right()) == UR || g.get(c.right()) == RD || g.get(c.right()) == UD
	if top_block {
		tmp[UD] = false
		tmp[UL] = false
		tmp[UR] = false
	}
	if bottom_block {
		tmp[UD] = false
		tmp[LD] = false
		tmp[RD] = false
	}
	if left_block {
		tmp[LR] = false
		tmp[LD] = false
		tmp[UL] = false
	}
	if right_block {
		tmp[LR] = false
		tmp[RD] = false
		tmp[UR] = false
	}
	top_open := g.get(c.up()) == RD || g.get(c.up()) == LD || g.get(c.up()) == UD
	bottom_open := g.get(c.down()) == UR || g.get(c.down()) == UL || g.get(c.down()) == UD
	left_open := g.get(c.left()) == UR || g.get(c.left()) == RD || g.get(c.left()) == LR
	right_open := g.get(c.right()) == UL || g.get(c.right()) == LD || g.get(c.right()) == LR
	if top_open {
		tmp[LR] = false
		tmp[LD] = false
		tmp[RD] = false
	}
	if bottom_open {
		tmp[LR] = false
		tmp[UL] = false
		tmp[UR] = false
	}
	if left_open {
		tmp[UD] = false
		tmp[UR] = false
		tmp[RD] = false
	}
	if right_open {
		tmp[UD] = false
		tmp[UL] = false
		tmp[LD] = false
	}
	res := []int{}
	for key, val := range tmp {
		if val {
			res = append(res, key)
		}
	}
	return res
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

func (g Grid) size() int {
	res := 0
	for _, row := range g.grid {
		for _, elmt := range row {
			if elmt != BLOCK && elmt != BLOCK {
				res += 1
			}
		}
	}
	return res
}

func decideTile(grid Grid, c coordinate) bool {
	res := true
	if grid.get(c) == EMPTY {
		p := grid.possible(c)
		if len(p) == 1 {
			grid.set(c, p[0])
		}
		if len(p) == 0 {
			return false
		}
		if grid.get(c) != EMPTY {
			res = res && decideTile(grid, c.up())
			res = res && decideTile(grid, c.down())
			res = res && decideTile(grid, c.left())
			res = res && decideTile(grid, c.right())
		}
	}
	return res
}

func decideTile2(grid Grid, c coordinate, visited *map[coordinate]bool) bool {
	res := true
	if grid.get(c) == EMPTY {
		p := grid.possible(c)
		if len(p) == 1 {
			grid.set(c, p[0])
			(*visited)[c] = true
		}
		if len(p) == 0 {
			return false
		}
		if grid.get(c) != EMPTY {
			res = res && decideTile2(grid, c.up(), visited)
			res = res && decideTile2(grid, c.down(), visited)
			res = res && decideTile2(grid, c.left(), visited)
			res = res && decideTile2(grid, c.right(), visited)
		}
	}
	return res
}

func hasLoop(grid Grid, c coordinate) (bool, int) {
	visited := make(map[coordinate]bool)
	queue := [][2]coordinate{{c, c}}
	for len(queue) > 0 {
		top := queue[0]
		v, ok := visited[top[0]]
		if ok && v {
			return true, len(visited)
		}
		visited[top[0]] = true
		queue = queue[1:]
		if grid.get(top[0]) == EMPTY || grid.get(top[0]) == BLOCK {
			return false, len(visited)
		}
		neigh := top[0].neighbours(grid.get(top[0]))
		if neigh[0] == top[1] || top[1] == top[0] {
			queue = append(queue, [2]coordinate{neigh[1], top[0]})
		} else if neigh[1] == top[1] {
			queue = append(queue, [2]coordinate{neigh[0], top[0]})
		} else {
			return true, 0
		}
	}
	return false, len(visited)
}

func fill(grid Grid) {
	for i, row := range grid.grid {
		for j := range row {
			decideTile(grid, coordinate{i, j})
		}
	}
}

func guess(grid Grid) (Grid, bool) {
	var start coordinate
Outer:
	for i, row := range grid.grid {
		for j, elmt := range row {
			c := coordinate{i, j}
			if elmt != BLOCK {
				start = c
			}
			if elmt == EMPTY {
				p := grid.possible(c)
				start = c
				if len(p) == 0 {
					return grid, false
				}
			Inner:
				for _, option := range p {
					g := grid.copy()
					g.set(c, option)
					visited := make(map[coordinate]bool)
					test := decideTile2(g, c.up(), &visited)
					test = test && decideTile2(g, c.down(), &visited)
					test = test && decideTile2(g, c.left(), &visited)
					test = test && decideTile2(g, c.right(), &visited)
					if !test {
						continue Inner
					}
					for key := range visited {
						loop, size := hasLoop(g, key)
						if loop {
							if size == g.size() {
								return g, true
							} else {
								continue Inner
							}
						}
					}
					g, ok := guess(g)
					if ok {
						return g, ok
					}
				}
				break Outer
			}
		}
	}
	loop, size := hasLoop(grid, start)
	return grid, loop && size == grid.size()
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
