package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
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

type Position struct {
	x int
	y int
}

func (p Position) up() Position {
	return Position{p.x - 1, p.y}
}

func (p Position) constrained_up(maze Maze) Position {
	if !maze.labyrinth[p.x-1][p.y] {
		return p
	}
	return Position{p.x - 1, p.y}
}

func (p Position) down() Position {
	return Position{p.x + 1, p.y}
}

func (p Position) constrained_down(maze Maze) Position {
	if !maze.labyrinth[p.x+1][p.y] {
		return p
	}
	return Position{p.x + 1, p.y}
}

func (p Position) left() Position {
	return Position{p.x, p.y - 1}
}

func (p Position) constrained_left(maze Maze) Position {
	if !maze.labyrinth[p.x][p.y-1] {
		return p
	}
	return Position{p.x, p.y - 1}
}

func (p Position) right() Position {
	return Position{p.x, p.y + 1}
}

func (p Position) constrained_right(maze Maze) Position {
	if !maze.labyrinth[p.x][p.y+1] {
		return p
	}
	return Position{p.x, p.y + 1}
}

type Distance struct {
	position Position
	dist     int
}

type MultiDistance struct {
	positions []Position
	dist      int
	min       int
}

type Maze struct {
	labyrinth [][]bool
	robots    []Position
	shelters  []Position
}

func (m Maze) end(pos []Position) bool {
	for i := range pos {
		if pos[i] != m.shelters[i] {
			return false
		}
	}
	return true
}

func parseMaze(lines []string) Maze {
	labyrinth := [][]bool{}
	robots := []Position{}
	shelters := []Position{}
	for i, line := range lines {
		labyrinth = append(labyrinth, []bool{})
		for j, elmt := range line {
			switch elmt {
			case '@':
				robots = append(robots, Position{i, j})
				labyrinth[i] = append(labyrinth[i], true)
			case 'S':
				shelters = append(shelters, Position{i, j})
				labyrinth[i] = append(labyrinth[i], true)
			case '#':
				labyrinth[i] = append(labyrinth[i], false)
			case '.':
				labyrinth[i] = append(labyrinth[i], true)
			}
		}
	}
	return Maze{labyrinth, robots, shelters}
}

func readFile(filePath string) []Maze {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	mazes := []Maze{}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	buffer := []string{}
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			mazes = append(mazes, parseMaze(buffer))
			buffer = []string{}
		} else {
			buffer = append(buffer, line)
		}
	}
	if len(buffer) > 0 {
		mazes = append(mazes, parseMaze(buffer))
	}
	return mazes
}

func robotToShelter(maze Maze, robot Position, shelter Position, ch chan []int, wg *sync.WaitGroup) {
	distances := []int{}
	visited := make(map[Position]int)
	defer wg.Done()
	queue := []Distance{{robot, 0}}
	for len(queue) > 0 {
		top := queue[0]
		queue = queue[1:]
		d, ok := visited[top.position]
		if !maze.labyrinth[top.position.x][top.position.y] || (ok && d <= top.dist+1) {
			continue
		}
		visited[top.position] = top.dist + 1
		if top.position == shelter {
			break
		}
		queue = append(queue, Distance{top.position.up(), top.dist + 1})
		queue = append(queue, Distance{top.position.down(), top.dist + 1})
		queue = append(queue, Distance{top.position.left(), top.dist + 1})
		queue = append(queue, Distance{top.position.right(), top.dist + 1})
	}
	for _, shelter := range maze.shelters {
		dist, ok := visited[shelter]
		if ok {
			distances = append(distances, dist-1)
		} else {
			distances = append(distances, -1)
		}
	}
	ch <- distances
}

func pseudeHash(pos []Position) string {
	return fmt.Sprint(pos)
}

func robotsToShelter(maze Maze, c chan int, w *sync.WaitGroup) {
	rps := maze.robots
	defer w.Done()
	visited := make(map[string]int)
	queue := []MultiDistance{{rps, 0, findCustomPaths(maze, maze.robots)}}
	for len(queue) > 0 {
		top := queue[0]
		queue = queue[1:]
		if maze.end(top.positions) {
			break
		}
		new_pos := [4][]Position{}
		for _, pos := range top.positions {
			new_pos[0] = append(new_pos[0], pos.constrained_up(maze))
		}
		for _, pos := range top.positions {
			new_pos[1] = append(new_pos[1], pos.constrained_down(maze))
		}
		for _, pos := range top.positions {
			new_pos[2] = append(new_pos[2], pos.constrained_left(maze))
		}
		for _, pos := range top.positions {
			new_pos[3] = append(new_pos[3], pos.constrained_right(maze))
		}
		for _, new_p := range new_pos {
			d, ok := visited[pseudeHash(new_p)]
			if ok && d <= top.dist+1 {
				continue
			}
			visited[pseudeHash(new_p)] = top.dist + 1
			new_min := top.dist + 1 + findCustomPaths(maze, new_p)
			queue = append(queue, MultiDistance{new_p, top.dist + 1, new_min})
		}
		slices.SortFunc(queue, func(a, b MultiDistance) int {
			return cmp.Compare(a.min, b.min)
		})
	}
	c <- visited[pseudeHash(maze.shelters)]
}

func findPaths(maze Maze, c chan int, w *sync.WaitGroup) {
	ch := make(chan []int, len(maze.robots))
	defer w.Done()
	var wg sync.WaitGroup
	for i := range maze.robots {
		wg.Add(1)
		go robotToShelter(maze, maze.robots[i], maze.shelters[i], ch, &wg)
	}
	wg.Wait()
	close(ch)
	res := 0
	for dist := range ch {
		for _, val := range dist {
			if val != -1 {
				res += val
				break
			}
		}
	}
	c <- res
}

func findCustomPaths(maze Maze, positions []Position) int {
	ch := make(chan []int, len(maze.robots))
	var wg sync.WaitGroup
	for i := range maze.robots {
		wg.Add(1)
		go robotToShelter(maze, positions[i], maze.shelters[i], ch, &wg)
	}
	wg.Wait()
	close(ch)
	res := 0
	for dist := range ch {
		for _, val := range dist {
			if val != -1 && val > res {
				res = val
				break
			}
		}
	}
	return res
}

func partOne() {
	result := 1
	start := time.Now()
	mazes := readFile("INPUT")
	c := make(chan int, len(mazes))
	var w sync.WaitGroup
	for _, maze := range mazes {
		w.Add(1)
		go findPaths(maze, c, &w)
	}
	w.Wait()
	close(c)
	for val := range c {
		result *= val
	}
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	result := 1
	start := time.Now()
	mazes := readFile("INPUT")
	c := make(chan int, len(mazes))
	var w sync.WaitGroup
	for _, maze := range mazes {
		w.Add(1)
		go robotsToShelter(maze, c, &w)
	}
	w.Wait()
	close(c)
	for val := range c {
		result *= val
	}
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "10 - Icy Expanse" + Reset)
	partOne()
	partTwo()
}
